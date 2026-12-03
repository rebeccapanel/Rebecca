package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const (
	TokenPrefix      = "rbmcp_"
	maxMemories      = 200
	maxMemoryTitle   = 160
	maxMemoryContent = 4000
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
)

type Memory struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	UpdatedAt int64  `json:"updated_at"`
}

type Token struct {
	ID         int64  `json:"id"`
	AdminID    int64  `json:"admin_id"`
	Admin      string `json:"admin"`
	Name       string `json:"name"`
	Hint       string `json:"hint"`
	CreatedAt  int64  `json:"created_at"`
	LastUsedAt *int64 `json:"last_used_at"`
	ExpiresAt  *int64 `json:"expires_at"`
}

type Store struct{ DB *sql.DB }

func (s Store) Settings(ctx context.Context) (Settings, error) {
	var raw string
	err := s.DB.QueryRowContext(ctx, `SELECT data FROM mcp_settings WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultSettings(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var stored Settings
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return Settings{}, err
	}
	return Normalize(stored)
}

func (s Store) SaveSettings(ctx context.Context, settings Settings) (Settings, error) {
	settings, err := Normalize(settings)
	if err != nil {
		return Settings{}, errors.Join(ErrInvalid, err)
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return Settings{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Settings{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM mcp_settings WHERE id = 1`); err != nil {
		return Settings{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO mcp_settings (id, data, updated_at) VALUES (1, ?, ?)`, string(raw), time.Now().Unix()); err != nil {
		return Settings{}, err
	}
	return settings, tx.Commit()
}

func (s Store) Memories(ctx context.Context) ([]Memory, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, title, content, updated_at FROM mcp_memories ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Memory{}
	for rows.Next() {
		var item Memory
		if err := rows.Scan(&item.ID, &item.Title, &item.Content, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// SaveMemory creates an entry when id is zero and replaces it otherwise.
func (s Store) SaveMemory(ctx context.Context, id int64, title, content string) (Memory, error) {
	title, content = strings.TrimSpace(title), strings.TrimSpace(content)
	if title == "" || content == "" || len(title) > maxMemoryTitle || len(content) > maxMemoryContent {
		return Memory{}, errors.Join(ErrInvalid, errors.New("memory needs a title up to 160 bytes and content up to 4000 bytes"))
	}
	item := Memory{ID: id, Title: title, Content: content, UpdatedAt: time.Now().Unix()}
	if id == 0 {
		var count int
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_memories`).Scan(&count); err != nil {
			return Memory{}, err
		}
		if count >= maxMemories {
			return Memory{}, errors.Join(ErrInvalid, errors.New("memory is full"))
		}
		result, err := s.DB.ExecContext(ctx, `INSERT INTO mcp_memories (title, content, updated_at) VALUES (?, ?, ?)`, title, content, item.UpdatedAt)
		if err != nil {
			return Memory{}, err
		}
		item.ID, err = result.LastInsertId()
		return item, err
	}
	var exists int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_memories WHERE id = ?`, id).Scan(&exists); err != nil {
		return Memory{}, err
	}
	if exists == 0 {
		return Memory{}, ErrNotFound
	}
	_, err := s.DB.ExecContext(ctx, `UPDATE mcp_memories SET title = ?, content = ?, updated_at = ? WHERE id = ?`, title, content, item.UpdatedAt, id)
	return item, err
}

func (s Store) DeleteMemory(ctx context.Context, id int64) error {
	return affected(s.DB.ExecContext(ctx, `DELETE FROM mcp_memories WHERE id = ?`, id))
}

func affected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return ErrNotFound
	}
	return err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s Store) CreateToken(ctx context.Context, adminID int64, name string, days int) (Token, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 || days < 0 || days > 3650 {
		return Token{}, "", errors.Join(ErrInvalid, errors.New("token needs a name up to 64 bytes and a lifetime of 0 to 3650 days"))
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return Token{}, "", err
	}
	secret := TokenPrefix + base64.RawURLEncoding.EncodeToString(random)
	now := time.Now()
	item := Token{AdminID: adminID, Name: name, Hint: secret[len(secret)-4:], CreatedAt: now.Unix()}
	if days > 0 {
		expires := now.AddDate(0, 0, days).Unix()
		item.ExpiresAt = &expires
	}
	result, err := s.DB.ExecContext(ctx, `INSERT INTO mcp_tokens (admin_id, name, token_hash, hint, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
		adminID, name, hashToken(secret), item.Hint, item.CreatedAt, item.ExpiresAt)
	if err != nil {
		return Token{}, "", err
	}
	item.ID, err = result.LastInsertId()
	return item, secret, err
}

// Tokens lists one admin's tokens, or every token when adminID is zero.
func (s Store) Tokens(ctx context.Context, adminID int64) ([]Token, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT t.id, t.admin_id, COALESCE(a.username, ''), t.name, t.hint, t.created_at, t.last_used_at, t.expires_at
FROM mcp_tokens t LEFT JOIN admins a ON a.id = t.admin_id WHERE ? = 0 OR t.admin_id = ? ORDER BY t.id`, adminID, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		var item Token
		if err := rows.Scan(&item.ID, &item.AdminID, &item.Admin, &item.Name, &item.Hint, &item.CreatedAt, &item.LastUsedAt, &item.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s Store) DeleteToken(ctx context.Context, id, adminID int64) error {
	return affected(s.DB.ExecContext(ctx, `DELETE FROM mcp_tokens WHERE id = ? AND (? = 0 OR admin_id = ?)`, id, adminID, adminID))
}

func (s Store) TokenOwner(ctx context.Context, secret string) (int64, error) {
	if !strings.HasPrefix(secret, TokenPrefix) {
		return 0, ErrNotFound
	}
	var id, adminID int64
	var lastUsed, expires sql.NullInt64
	err := s.DB.QueryRowContext(ctx, `SELECT id, admin_id, last_used_at, expires_at FROM mcp_tokens WHERE token_hash = ?`, hashToken(secret)).Scan(&id, &adminID, &lastUsed, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	now := time.Now().Unix()
	if expires.Valid && expires.Int64 <= now {
		return 0, ErrNotFound
	}
	if now-lastUsed.Int64 >= 60 {
		if _, err := s.DB.ExecContext(ctx, `UPDATE mcp_tokens SET last_used_at = ? WHERE id = ?`, now, id); err != nil {
			return 0, err
		}
	}
	return adminID, nil
}
