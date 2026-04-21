package repository

import (
	"authserver/internal/database"
	"authserver/internal/models"
	"database/sql"
	"errors"
	"fmt"
)

type AdminRepository struct {
	db *database.DB
}

func NewAdminRepository(db *database.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) FindByUsername(username string) (*models.Admin, error) {
	row := r.db.QueryRow(
		`SELECT id, username, password_hash, created_at FROM admins WHERE username = ?`,
		username,
	)
	var a models.Admin
	if err := row.Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan admin: %w", err)
	}
	return &a, nil
}

func (r *AdminRepository) Create(username, passwordHash string) (*models.Admin, error) {
	res, err := r.db.Exec(
		`INSERT INTO admins (username, password_hash) VALUES (?, ?)`,
		username, passwordHash,
	)
	if err != nil {
		return nil, fmt.Errorf("insert admin: %w", err)
	}
	id, _ := res.LastInsertId()
	return r.FindByID(id)
}

func (r *AdminRepository) FindByID(id int64) (*models.Admin, error) {
	row := r.db.QueryRow(
		`SELECT id, username, password_hash, created_at FROM admins WHERE id = ?`, id,
	)
	var a models.Admin
	if err := row.Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt); err != nil {
		return nil, fmt.Errorf("scan admin: %w", err)
	}
	return &a, nil
}

func (r *AdminRepository) Exists() (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM admins`).Scan(&count)
	return count > 0, err
}
