package handlers

import (
	"authserver/internal/config"
	"authserver/internal/middleware"
	"authserver/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AdminRepo interface {
	FindByUsername(username string) (*models.Admin, error)
	Create(username, passwordHash string) (*models.Admin, error)
	Exists() (bool, error)
}

type AuthHandler struct {
	cfg       *config.Config
	adminRepo AdminRepo
}

func NewAuthHandler(cfg *config.Config, adminRepo AdminRepo) *AuthHandler {
	return &AuthHandler{cfg: cfg, adminRepo: adminRepo}
}

// EnsureDefaultAdmin creates the default admin from config if no admin exists.
func (h *AuthHandler) EnsureDefaultAdmin() error {
	exists, err := h.adminRepo.Exists()
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(h.cfg.AdminPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = h.adminRepo.Create(h.cfg.AdminUser, string(hash))
	return err
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login handles POST /admin/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	admin, err := h.adminRepo.FindByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if admin == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, err := h.generateToken(admin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"username":   admin.Username,
		"expires_in": 24 * 3600,
	})
}

func (h *AuthHandler) generateToken(admin *models.Admin) (string, error) {
	claims := middleware.Claims{
		AdminID:  admin.ID,
		Username: admin.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   admin.Username,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.cfg.JWTSecret))
}
