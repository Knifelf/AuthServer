package handlers

import (
	"authserver/internal/models"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// KeyRepo defines what the handler needs from the repository layer.
type KeyRepo interface {
	Create(keyValue, description string, expiresAt *time.Time) (*models.APIKey, error)
	FindByID(id int64) (*models.APIKey, error)
	FindByValue(keyValue string) (*models.APIKey, error)
	List() ([]*models.APIKey, error)
	Delete(id int64) error
	UpdateExpiry(id int64, expiresAt *time.Time) (*models.APIKey, error)
}

// errNotFound is a sentinel from the repository layer.
var errNotFound = errors.New("not found")

type KeyHandler struct {
	repo KeyRepo
}

func NewKeyHandler(repo KeyRepo) *KeyHandler {
	return &KeyHandler{repo: repo}
}

// CreateKey handles POST /api/keys
// Generates a random hex key, stores with optional expiry.
func (h *KeyHandler) CreateKey(c *gin.Context) {
	var req models.CreateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	keyValue, err := generateKey(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate key"})
		return
	}
	var expiresAt *time.Time
	if req.ExpiresIn != nil && *req.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(*req.ExpiresIn) * time.Hour)
		expiresAt = &t
	}
	key, err := h.repo.Create(keyValue, req.Description, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create key"})
		return
	}
	c.JSON(http.StatusCreated, key)
}

// ListKeys handles GET /api/keys
func (h *KeyHandler) ListKeys(c *gin.Context) {
	keys, err := h.repo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list keys"})
		return
	}
	if keys == nil {
		keys = []*models.APIKey{}
	}
	// Annotate with expired status
	now := time.Now()
	type keyResponse struct {
		*models.APIKey
		Expired bool `json:"expired"`
	}
	resp := make([]keyResponse, 0, len(keys))
	for _, k := range keys {
		expired := k.ExpiresAt != nil && k.ExpiresAt.Before(now)
		resp = append(resp, keyResponse{APIKey: k, Expired: expired})
	}
	c.JSON(http.StatusOK, gin.H{"keys": resp, "total": len(resp)})
}

// DeleteKey handles DELETE /api/keys/:id
func (h *KeyHandler) DeleteKey(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.Delete(id); err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete key"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "key deleted"})
}

// UpdateKeyExpiry handles PUT /api/keys/:id/expiry
func (h *KeyHandler) UpdateKeyExpiry(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req models.UpdateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var expiresAt *time.Time
	if req.ExpiresIn != nil {
		if *req.ExpiresIn > 0 {
			t := time.Now().Add(time.Duration(*req.ExpiresIn) * time.Hour)
			expiresAt = &t
		}
		// *req.ExpiresIn == 0 means never expire (expiresAt stays nil)
	}
	key, err := h.repo.UpdateExpiry(id, expiresAt)
	if err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update expiry"})
		return
	}
	c.JSON(http.StatusOK, key)
}

// GetKey handles GET /api/keys/:id
func (h *KeyHandler) GetKey(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	key, err := h.repo.FindByID(id)
	if err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, key)
}

// VerifyKey handles POST /api/keys/verify  (public endpoint)
// Body: {"key": "..."}
func (h *KeyHandler) VerifyKey(c *gin.Context) {
	var req struct {
		Key string `json:"key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key, err := h.repo.FindByValue(req.Key)
	if err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusUnauthorized, gin.H{"valid": false, "error": "key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if !key.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"valid": false, "error": "key is inactive"})
		return
	}
	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{"valid": false, "error": fmt.Sprintf("key expired at %s", key.ExpiresAt.Format(time.RFC3339))})
		return
	}
	c.JSON(http.StatusOK, gin.H{"valid": true, "key_id": key.ID, "description": key.Description})
}

func generateKey(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func parseID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

func isNotFound(err error) bool {
	return err != nil && err.Error() == "not found"
}
