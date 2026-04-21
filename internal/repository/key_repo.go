package repository

import (
	"authserver/internal/database"
	"authserver/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type KeyRepository struct {
	db *database.DB
}

func NewKeyRepository(db *database.DB) *KeyRepository {
	return &KeyRepository{db: db}
}

func (r *KeyRepository) Create(keyValue, description string, expiresAt *time.Time) (*models.APIKey, error) {
	res, err := r.db.Exec(
		`INSERT INTO api_keys (key_value, description, expires_at) VALUES (?, ?, ?)`,
		keyValue, description, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert key: %w", err)
	}
	id, _ := res.LastInsertId()
	return r.FindByID(id)
}

func (r *KeyRepository) FindByID(id int64) (*models.APIKey, error) {
	row := r.db.QueryRow(
		`SELECT id, key_value, description, expires_at, created_at, is_active FROM api_keys WHERE id = ?`, id,
	)
	return scanKey(row)
}

func (r *KeyRepository) FindByValue(keyValue string) (*models.APIKey, error) {
	row := r.db.QueryRow(
		`SELECT id, key_value, description, expires_at, created_at, is_active FROM api_keys WHERE key_value = ?`, keyValue,
	)
	return scanKey(row)
}

func (r *KeyRepository) List() ([]*models.APIKey, error) {
	rows, err := r.db.Query(
		`SELECT id, key_value, description, expires_at, created_at, is_active FROM api_keys ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query keys: %w", err)
	}
	defer rows.Close()
	var keys []*models.APIKey
	for rows.Next() {
		k, err := scanKey(rows)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *KeyRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM api_keys WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete key: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *KeyRepository) UpdateExpiry(id int64, expiresAt *time.Time) (*models.APIKey, error) {
	res, err := r.db.Exec(`UPDATE api_keys SET expires_at = ? WHERE id = ?`, expiresAt, id)
	if err != nil {
		return nil, fmt.Errorf("update expiry: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return r.FindByID(id)
}

func (r *KeyRepository) SetActive(id int64, active bool) error {
	activeInt := 0
	if active {
		activeInt = 1
	}
	_, err := r.db.Exec(`UPDATE api_keys SET is_active = ? WHERE id = ?`, activeInt, id)
	return err
}

// ErrNotFound is returned when a resource is not found.
var ErrNotFound = errors.New("not found")

type scanner interface {
	Scan(dest ...any) error
}

func scanKey(s scanner) (*models.APIKey, error) {
	var k models.APIKey
	var expiresAt sql.NullTime
	var isActiveInt int
	if err := s.Scan(&k.ID, &k.KeyValue, &k.Description, &expiresAt, &k.CreatedAt, &isActiveInt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan key: %w", err)
	}
	if expiresAt.Valid {
		k.ExpiresAt = &expiresAt.Time
	}
	k.IsActive = isActiveInt == 1
	return &k, nil
}
