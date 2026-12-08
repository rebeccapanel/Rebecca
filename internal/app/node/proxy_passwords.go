package node

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
)

// ProxyPasswords protects forward-proxy credentials with a key kept outside the database.
type ProxyPasswords struct {
	cipher atomic.Pointer[proxyPasswordCipher]
}

type proxyPasswordCipher struct {
	cipher.AEAD
}

func LoadProxyPasswords(ctx context.Context, db *sql.DB, path string) (*ProxyPasswords, error) {
	passwords := &ProxyPasswords{}
	if err := passwords.Reload(ctx, db, path); err != nil {
		return nil, err
	}
	return passwords, nil
}

// Reload verifies restored credentials before replacing the active key.
func (p *ProxyPasswords) Reload(ctx context.Context, db *sql.DB, path string) error {
	key, err := readProxyKey(path)
	if errors.Is(err, os.ErrNotExist) {
		var existing int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE proxy_password_sealed IS NOT NULL`).Scan(&existing); err != nil {
			return err
		}
		if existing == 0 {
			if err := createProxyKey(path); err != nil {
				return err
			}
		}
		key, err = readProxyKey(path)
	}
	if err != nil {
		return fmt.Errorf("read forward-proxy key %q: %w", path, err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return err
	}
	passwords := &proxyPasswordCipher{aead}
	if err := passwords.migrate(ctx, db); err != nil {
		return err
	}
	p.cipher.Store(passwords)
	return nil
}

func readProxyKey(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 || info.Size() != 32 {
		return nil, errors.New("key must be a private regular file containing 32 bytes")
	}
	key := make([]byte, 32)
	if _, err := file.ReadAt(key, 0); err != nil {
		return nil, err
	}
	return key, nil
}

func createProxyKey(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".proxy-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(key)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	if err := os.Link(file.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	parent, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Sync()
}

func (p *ProxyPasswords) Column() string {
	if p == nil {
		return "proxy_password"
	}
	return "proxy_password_sealed"
}

func (p *ProxyPasswords) Open(nodeID int64, stored string) (string, error) {
	if p == nil || stored == "" {
		return stored, nil
	}
	return p.cipher.Load().open(nodeID, stored)
}

func (p *proxyPasswordCipher) open(nodeID int64, stored string) (string, error) {
	token, err := base64.StdEncoding.DecodeString(stored)
	if err == nil {
		var plain []byte
		plain, err = p.AEAD.Open(nil, nil, token, proxyPasswordBinding(nodeID))
		if err == nil {
			return string(plain), nil
		}
	}
	return "", fmt.Errorf("could not decrypt the forward-proxy credential for node %d with the configured key", nodeID)
}

func (p *ProxyPasswords) seal(nodeID int64, password string) any {
	if password == "" {
		return nil
	}
	if p == nil {
		return password
	}
	return p.cipher.Load().seal(nodeID, password)
}

func (p *proxyPasswordCipher) seal(nodeID int64, password string) string {
	return base64.StdEncoding.EncodeToString(p.Seal(nil, nil, []byte(password), proxyPasswordBinding(nodeID)))
}

func proxyPasswordBinding(nodeID int64) []byte {
	return []byte("rebecca/forward-proxy/" + strconv.FormatInt(nodeID, 10))
}

func (p *proxyPasswordCipher) migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollbackQuiet(tx)
	rows, err := tx.QueryContext(ctx, `SELECT id, proxy_password, proxy_password_sealed FROM nodes
		WHERE proxy_password IS NOT NULL OR proxy_password_sealed IS NOT NULL`)
	if err != nil {
		return err
	}
	type legacyPassword struct {
		id    int64
		value any
	}
	var legacy []legacyPassword
	for rows.Next() {
		var id int64
		var plain, sealed sql.NullString
		if err := rows.Scan(&id, &plain, &sealed); err != nil {
			rows.Close()
			return err
		}
		if sealed.Valid {
			if _, err := p.open(id, sealed.String); err != nil {
				rows.Close()
				return err
			}
		}
		if plain.Valid {
			var value any
			if sealed.Valid {
				value = sealed.String
			} else if plain.String != "" {
				value = p.seal(id, plain.String)
			}
			legacy = append(legacy, legacyPassword{id, value})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, entry := range legacy {
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET proxy_password = NULL, proxy_password_sealed = ?
			WHERE id = ? AND proxy_password IS NOT NULL`, entry.value, entry.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
