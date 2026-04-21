package models

import "time"

type APIKey struct {
	ID          int64      `json:"id"`
	KeyValue    string     `json:"key_value"`
	Description string     `json:"description"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	IsActive    bool       `json:"is_active"`
}

type CreateKeyRequest struct {
	Description string `json:"description" binding:"required"`
	ExpiresIn   *int   `json:"expires_in,omitempty"` // hours from now, nil = never
}

type UpdateKeyRequest struct {
	ExpiresIn *int `json:"expires_in"` // hours from now, nil = never expire
}
