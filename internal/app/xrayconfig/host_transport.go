package xrayconfig

import (
	"maps"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// HostTransport reads the same transport and aliases as StreamConfig.Build.
// Do not merge an obsolete settings object into the one selected by Core.
func HostTransport(stream map[string]any) (string, map[string]any) {
	network := streamNetwork(stream)
	switch network {
	case "websocket":
		network = "ws"
	case "mkcp":
		network = "kcp"
	case "gun":
		network = "grpc"
	}
	switch network {
	case "raw", "tcp":
		if raw, ok := stream["rawSettings"].(map[string]any); ok {
			return network, raw
		}
		return network, mapValue(stream["tcpSettings"])
	case "splithttp", "xhttp":
		settings, ok := stream["xhttpSettings"].(map[string]any)
		if !ok {
			settings = mapValue(stream["splithttpSettings"])
		}
		if extra, ok := settings["extra"].(map[string]any); ok {
			resolved := maps.Clone(extra)
			for _, key := range []string{"host", "path", "mode"} {
				delete(resolved, key)
				copyOptional(resolved, key, settings)
			}
			settings = resolved
		}
		return network, settings
	}
	return network, mapValue(stream[NetworkSettingsKey(network)])
}

// RealityShortIDs retains an explicitly permitted empty short ID. It is
// different from an omitted host selection, which inherits the first entry.
func RealityShortIDs(settings map[string]any) []string {
	for _, source := range []map[string]any{settings, mapValue(settings["settings"])} {
		for _, key := range []string{"shortIds", "shortId"} {
			var ids []string
			switch value := source[key].(type) {
			case []string:
				ids = value
			case []any:
				for _, item := range value {
					if id, ok := item.(string); ok {
						ids = append(ids, id)
					}
				}
			case string:
				ids = []string{value}
			}
			if len(ids) != 0 {
				return ids
			}
		}
	}
	return nil
}

func VLESSEncrypted(settings map[string]any) bool {
	value := jsonvalue.FirstNonEmpty(settings["decryption"], settings["encryption"])
	return value != "" && value != "none"
}
