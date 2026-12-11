package system

import (
	"context"
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	dashboardapp "github.com/rebeccapanel/rebecca/internal/app/dashboard"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gonet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

const (
	historyMaxEntries     = 600
	historySampleInterval = 30 * time.Second
)

type MetricsProvider interface {
	Snapshot(ctx context.Context) (MetricsSnapshot, error)
}

type Service struct {
	db        *sql.DB
	dialect   string
	dashboard dashboardapp.Repository
	metrics   MetricsProvider
	version   string
	channel   string

	mu                 sync.Mutex
	cpuHistory         []HistoryEntry
	memoryHistory      []HistoryEntry
	swapHistory        []HistoryEntry
	diskHistory        []HistoryEntry
	networkHistory     []NetworkHistoryEntry
	panelCPUHistory    []HistoryEntry
	panelMemoryHistory []HistoryEntry
}

func NewService(db *sql.DB, dialect string, version string) *Service {
	return NewServiceWithProvider(db, dialect, version, NewGopsutilMetricsProvider())
}

func NewServiceWithProvider(db *sql.DB, dialect string, version string, provider MetricsProvider) *Service {
	if version == "" || version == DefaultVersion {
		version = runningVersion()
	}
	if provider == nil {
		provider = NewGopsutilMetricsProvider()
	}
	return &Service{
		db:        db,
		dialect:   dialect,
		dashboard: dashboardapp.NewRepository(db, dialect),
		metrics:   provider,
		version:   version,
		channel:   DefaultRuntimeDetector{}.Info().Channel,
	}
}

func (s *Service) Stats(ctx context.Context, admin dashboardapp.AdminContext) (SystemStats, error) {
	snapshot, err := s.metrics.Snapshot(ctx)
	if err != nil {
		return SystemStats{}, err
	}
	summary, err := s.dashboard.SystemSummary(ctx, dashboardapp.SystemSummaryRequest{Admin: admin})
	if err != nil {
		return SystemStats{}, err
	}
	xrayRunning, xrayVersion, err := s.connectedNodeRuntime(ctx)
	if err != nil {
		return SystemStats{}, err
	}
	history := s.appendHistory(snapshot)
	lastTelegramError := s.telegramLastError(ctx)
	lastXrayError := s.lastXrayError(ctx)

	return SystemStats{
		Version:               s.version,
		Channel:               s.channel,
		OS:                    snapshot.OS,
		CPUCores:              snapshot.CPUCores,
		CPUThreads:            snapshot.CPUThreads,
		CPUFrequencyHz:        snapshot.CPUFrequencyHz,
		CPUUsage:              snapshot.CPUUsage,
		TotalUser:             summary.TotalUser,
		OnlineUsers:           summary.OnlineUsers,
		OnlineUsersUsage:      summary.OnlineUsersUsage,
		UsersActive:           summary.UsersActive,
		UsersOnHold:           summary.UsersOnHold,
		UsersDisabled:         summary.UsersDisabled,
		UsersExpired:          summary.UsersExpired,
		UsersLimited:          summary.UsersLimited,
		IncomingBandwidth:     summary.IncomingBandwidth,
		OutgoingBandwidth:     summary.OutgoingBandwidth,
		PanelTotalBandwidth:   summary.PanelTotalBandwidth,
		IncomingBandwidthRate: snapshot.IncomingBandwidthSpeed,
		OutgoingBandwidthRate: snapshot.OutgoingBandwidthSpeed,
		Memory:                snapshot.Memory,
		Swap:                  snapshot.Swap,
		Disk:                  snapshot.Disk,
		LoadAvg:               snapshot.LoadAvg,
		UptimeSeconds:         snapshot.UptimeSeconds,
		PanelUptimeSeconds:    snapshot.PanelUptimeSeconds,
		XrayUptimeSeconds:     0,
		XrayRunning:           xrayRunning,
		XrayVersion:           xrayVersion,
		AppMemory:             snapshot.AppMemory,
		AppThreads:            snapshot.AppThreads,
		PanelCPUPercent:       snapshot.PanelCPUPercent,
		PanelMemoryPercent:    snapshot.PanelMemoryPercent,
		CPUHistory:            history.cpu,
		MemoryHistory:         history.memory,
		SwapHistory:           history.swap,
		DiskHistory:           history.disk,
		NetworkHistory:        history.network,
		PanelCPUHistory:       history.panelCPU,
		PanelMemoryHistory:    history.panelMemory,
		PersonalUsage:         summary.PersonalUsage,
		AdminOverview:         summary.AdminOverview,
		LastXrayError:         lastXrayError,
		LastTelegramError:     lastTelegramError,
	}, nil
}

func (s *Service) telegramLastError(ctx context.Context) *string {
	if s.db == nil {
		return nil
	}
	hasTable, err := hasSystemTable(ctx, s.db, s.dialect, "telegram_settings")
	if err != nil || !hasTable {
		return nil
	}
	hasColumn, err := hasSystemColumn(ctx, s.db, s.dialect, "telegram_settings", "last_error")
	if err != nil || !hasColumn {
		return nil
	}
	var value sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT last_error FROM telegram_settings ORDER BY id DESC LIMIT 1`).Scan(&value); err != nil {
		return nil
	}
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return nil
	}
	result := value.String
	return &result
}

func (s *Service) lastXrayError(ctx context.Context) *string {
	if s.db == nil {
		return nil
	}
	hasTable, err := hasSystemTable(ctx, s.db, s.dialect, "nodes")
	if err != nil || !hasTable {
		return nil
	}
	for _, column := range []string{"message", "name", "status"} {
		hasColumn, err := hasSystemColumn(ctx, s.db, s.dialect, "nodes", column)
		if err != nil || !hasColumn {
			return nil
		}
	}
	var name, message sql.NullString
	query := `
SELECT name, message
FROM nodes
WHERE LOWER(COALESCE(status, '')) = 'error' AND TRIM(COALESCE(message, '')) <> ''
ORDER BY id
LIMIT 1`
	if err := s.db.QueryRowContext(ctx, query).Scan(&name, &message); err != nil {
		return nil
	}
	text := strings.TrimSpace(message.String)
	if text == "" {
		return nil
	}
	if len(text) > 3000 {
		text = text[:3000] + "..."
	}
	label := strings.TrimSpace(name.String)
	if label != "" {
		text = "Node " + label + ": " + text
	}
	return &text
}

func hasSystemTable(ctx context.Context, db *sql.DB, dialect string, table string) (bool, error) {
	var exists int
	switch strings.ToLower(strings.TrimSpace(dialect)) {
	case "mysql":
		err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?`, table).Scan(&exists)
		return exists > 0, err
	default:
		err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&exists)
		return exists > 0, err
	}
}

func hasSystemColumn(ctx context.Context, db *sql.DB, dialect string, table string, column string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(dialect)) {
	case "mysql":
		var exists int
		err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`, table, column).Scan(&exists)
		return exists > 0, err
	default:
		rows, err := db.QueryContext(ctx, `PRAGMA table_info("`+strings.ReplaceAll(table, `"`, `""`)+`")`)
		if err != nil {
			return false, err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int
			var name, typ string
			var notNull int
			var defaultValue any
			var pk int
			if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
				return false, err
			}
			if strings.EqualFold(name, column) {
				return true, nil
			}
		}
		return false, rows.Err()
	}
}

type historySnapshot struct {
	cpu         []HistoryEntry
	memory      []HistoryEntry
	swap        []HistoryEntry
	disk        []HistoryEntry
	network     []NetworkHistoryEntry
	panelCPU    []HistoryEntry
	panelMemory []HistoryEntry
}

func (s *Service) appendHistory(snapshot MetricsSnapshot) historySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	timestamp := snapshot.Timestamp
	if timestamp <= 0 {
		timestamp = time.Now().Unix()
	}
	appendSample := len(s.cpuHistory) == 0 || timestamp-s.cpuHistory[len(s.cpuHistory)-1].Timestamp >= int64(historySampleInterval/time.Second)
	if appendSample {
		s.cpuHistory = appendBounded(s.cpuHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.CPUUsage})
		s.memoryHistory = appendBounded(s.memoryHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.Memory.Percent})
		s.swapHistory = appendBounded(s.swapHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.Swap.Percent})
		s.diskHistory = appendBounded(s.diskHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.Disk.Percent})
		s.networkHistory = appendBounded(s.networkHistory, NetworkHistoryEntry{Timestamp: timestamp, Incoming: snapshot.IncomingBandwidthSpeed, Outgoing: snapshot.OutgoingBandwidthSpeed})
		s.panelCPUHistory = appendBounded(s.panelCPUHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.PanelCPUPercent})
		s.panelMemoryHistory = appendBounded(s.panelMemoryHistory, HistoryEntry{Timestamp: timestamp, Value: snapshot.PanelMemoryPercent})
	} else {
		sampleTimestamp := s.cpuHistory[len(s.cpuHistory)-1].Timestamp
		s.cpuHistory[len(s.cpuHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.CPUUsage}
		s.memoryHistory[len(s.memoryHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.Memory.Percent}
		s.swapHistory[len(s.swapHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.Swap.Percent}
		s.diskHistory[len(s.diskHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.Disk.Percent}
		s.networkHistory[len(s.networkHistory)-1] = NetworkHistoryEntry{Timestamp: sampleTimestamp, Incoming: snapshot.IncomingBandwidthSpeed, Outgoing: snapshot.OutgoingBandwidthSpeed}
		s.panelCPUHistory[len(s.panelCPUHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.PanelCPUPercent}
		s.panelMemoryHistory[len(s.panelMemoryHistory)-1] = HistoryEntry{Timestamp: sampleTimestamp, Value: snapshot.PanelMemoryPercent}
	}

	return historySnapshot{
		cpu:         append([]HistoryEntry(nil), s.cpuHistory...),
		memory:      append([]HistoryEntry(nil), s.memoryHistory...),
		swap:        append([]HistoryEntry(nil), s.swapHistory...),
		disk:        append([]HistoryEntry(nil), s.diskHistory...),
		network:     append([]NetworkHistoryEntry(nil), s.networkHistory...),
		panelCPU:    append([]HistoryEntry(nil), s.panelCPUHistory...),
		panelMemory: append([]HistoryEntry(nil), s.panelMemoryHistory...),
	}
}

func appendBounded[T any](items []T, item T) []T {
	items = append(items, item)
	if len(items) <= historyMaxEntries {
		return items
	}
	copy(items, items[len(items)-historyMaxEntries:])
	return items[:historyMaxEntries]
}

func (s *Service) connectedNodeRuntime(ctx context.Context) (bool, *string, error) {
	var version sql.NullString
	err := s.db.QueryRowContext(
		ctx,
		`SELECT xray_version FROM nodes WHERE LOWER(COALESCE(status, '')) = 'connected' ORDER BY id LIMIT 1`,
	).Scan(&version)
	if err == sql.ErrNoRows {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	if version.Valid && version.String != "" {
		value := version.String
		return true, &value, nil
	}
	return true, nil, nil
}

type GopsutilMetricsProvider struct {
	mu             sync.Mutex
	cpuInfoOnce    sync.Once
	cpuCores       int
	cpuThreads     int
	cpuFrequencyHz float64
	osName         string
	process        *process.Process
	lastNet        *gonet.IOCountersStat
	lastNetAt      time.Time
}

func NewGopsutilMetricsProvider() *GopsutilMetricsProvider {
	proc, _ := process.NewProcess(int32(os.Getpid()))
	if proc != nil {
		_, _ = proc.CPUPercent()
	}
	return &GopsutilMetricsProvider{process: proc}
}

func (p *GopsutilMetricsProvider) Snapshot(ctx context.Context) (MetricsSnapshot, error) {
	now := time.Now()
	result := MetricsSnapshot{Timestamp: now.Unix()}

	p.cpuInfoOnce.Do(func() {
		p.cpuThreads = runtime.NumCPU()
		if cores, err := cpu.CountsWithContext(ctx, false); err == nil && cores > 0 {
			p.cpuCores = cores
		} else {
			p.cpuCores = p.cpuThreads
		}
		if info, err := cpu.InfoWithContext(ctx); err == nil && len(info) > 0 && info[0].Mhz > 0 {
			p.cpuFrequencyHz = info[0].Mhz * 1_000_000
		}
		if hInfo, err := host.InfoWithContext(ctx); err == nil && hInfo != nil {
			p.osName = cleanOS(hInfo.Platform, hInfo.PlatformVersion)
			if p.osName == "" && hInfo.OS != "" {
				p.osName = cleanOS(hInfo.OS, hInfo.PlatformVersion)
			}
		}
	})
	result.CPUCores = p.cpuCores
	result.CPUThreads = p.cpuThreads
	result.CPUFrequencyHz = p.cpuFrequencyHz
	result.OS = p.osName
	if percents, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(percents) > 0 {
		result.CPUUsage = finitePercent(percents[0])
	}
	if memory, err := mem.VirtualMemoryWithContext(ctx); err == nil && memory != nil {
		result.Memory = UsageStats{
			Current: int64(memory.Used),
			Total:   int64(memory.Total),
			Percent: finitePercent(memory.UsedPercent),
		}
	}
	if swap, err := mem.SwapMemoryWithContext(ctx); err == nil && swap != nil {
		result.Swap = UsageStats{
			Current: int64(swap.Used),
			Total:   int64(swap.Total),
			Percent: finitePercent(swap.UsedPercent),
		}
	}
	if usage, err := disk.UsageWithContext(ctx, diskRoot()); err == nil && usage != nil {
		result.Disk = UsageStats{
			Current: int64(usage.Used),
			Total:   int64(usage.Total),
			Percent: finitePercent(usage.UsedPercent),
		}
	}
	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		result.LoadAvg = []float64{avg.Load1, avg.Load5, avg.Load15}
	} else {
		result.LoadAvg = []float64{}
	}
	if uptime, err := host.UptimeWithContext(ctx); err == nil {
		result.UptimeSeconds = int64(uptime)
	}
	p.populateProcess(ctx, now, &result)
	result.IncomingBandwidthSpeed, result.OutgoingBandwidthSpeed = p.realtimeBandwidth(ctx, now)
	return result, nil
}

func (p *GopsutilMetricsProvider) populateProcess(ctx context.Context, now time.Time, result *MetricsSnapshot) {
	if p.process == nil {
		return
	}
	if percent, err := p.process.CPUPercentWithContext(ctx); err == nil {
		result.PanelCPUPercent = finitePercent(percent)
	}
	if percent, err := p.process.MemoryPercentWithContext(ctx); err == nil {
		result.PanelMemoryPercent = finitePercent(float64(percent))
	}
	if createTime, err := p.process.CreateTimeWithContext(ctx); err == nil && createTime > 0 {
		result.PanelUptimeSeconds = maxInt64(0, now.Unix()-createTime/1000)
	}
	if info, err := p.process.MemoryInfoWithContext(ctx); err == nil && info != nil {
		result.AppMemory = int64(info.RSS)
	}
	if threads, err := p.process.NumThreadsWithContext(ctx); err == nil {
		result.AppThreads = int64(threads)
	}
}

func (p *GopsutilMetricsProvider) realtimeBandwidth(ctx context.Context, now time.Time) (int64, int64) {
	counters, err := gonet.IOCountersWithContext(ctx, false)
	if err != nil || len(counters) == 0 {
		return 0, 0
	}
	current := counters[0]
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lastNet == nil || p.lastNetAt.IsZero() {
		p.lastNet = &current
		p.lastNetAt = now
		return 0, 0
	}
	elapsed := now.Sub(p.lastNetAt).Seconds()
	if elapsed <= 0 {
		p.lastNet = &current
		p.lastNetAt = now
		return 0, 0
	}
	incoming := int64(math.Round(float64(current.BytesRecv-p.lastNet.BytesRecv) / elapsed))
	outgoing := int64(math.Round(float64(current.BytesSent-p.lastNet.BytesSent) / elapsed))
	p.lastNet = &current
	p.lastNetAt = now
	if incoming < 0 {
		incoming = 0
	}
	if outgoing < 0 {
		outgoing = 0
	}
	return incoming, outgoing
}

func diskRoot() string {
	if runtime.GOOS != "windows" {
		return string(os.PathSeparator)
	}
	wd, err := os.Getwd()
	if err != nil {
		return `C:\`
	}
	volume := filepath.VolumeName(wd)
	if volume == "" {
		return `C:\`
	}
	return volume + `\`
}

func finitePercent(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func cleanOS(platform, version string) string {
	platform = strings.TrimSpace(platform)
	version = strings.TrimSpace(version)
	if platform == "" {
		return ""
	}
	name := platform
	switch strings.ToLower(platform) {
	case "ubuntu":
		name = "Ubuntu"
	case "debian":
		name = "Debian"
	case "centos":
		name = "CentOS"
	case "rhel", "redhat":
		name = "RHEL"
	case "almalinux":
		name = "AlmaLinux"
	case "rocky":
		name = "Rocky Linux"
	case "arch":
		name = "Arch Linux"
	case "fedora":
		name = "Fedora"
	case "alpine":
		name = "Alpine"
	default:
		name = strings.ToUpper(platform[:1]) + strings.ToLower(platform[1:])
	}

	v := strings.TrimSpace(version)
	v = strings.TrimSuffix(v, " LTS")
	v = strings.TrimSuffix(v, " (LTS)")
	v = strings.TrimSpace(v)
	parts := strings.Split(v, ".")
	if len(parts) >= 3 && (name == "Ubuntu" || name == "Debian") {
		v = parts[0] + "." + parts[1]
	}

	if v != "" {
		return name + " " + v
	}
	return name
}

func runningVersion() string {
	tag := DefaultRuntimeDetector{}.Info().Tag
	if tag == nil {
		return DefaultVersion
	}
	value := strings.TrimPrefix(strings.TrimSpace(*tag), "v")
	if value == "" {
		return DefaultVersion
	}
	return value
}
