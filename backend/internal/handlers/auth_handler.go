package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"aeb-project/backend/configs"
	"aeb-project/backend/internal/middleware"
	"aeb-project/backend/internal/models"
	"aeb-project/backend/internal/services"
)

type AuthHandler struct {
	DB       *sql.DB
	Cfg      *configs.Config
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func NewAuthHandler(db *sql.DB, cfg *configs.Config) *AuthHandler {
	return &AuthHandler{
		DB:       db,
		Cfg:      cfg,
		attempts: make(map[string][]time.Time),
	}
}

func (h *AuthHandler) isRateLimited(ip string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	cutoff := time.Now().Add(-15 * time.Minute)
	recent := make([]time.Time, 0)
	for _, t := range h.attempts[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	h.attempts[ip] = recent
	return len(recent) >= 5
}

func (h *AuthHandler) recordFailure(ip string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.attempts[ip] = append(h.attempts[ip], time.Now())
}

func (h *AuthHandler) clearFailures(ip string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.attempts, ip)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	clientIP := c.ClientIP()
	if h.isRateLimited(clientIP) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed login attempts. Please try again in 15 minutes."})
		return
	}

	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid email and password"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	err := h.DB.QueryRow(
		`SELECT id, email, password_hash, full_name, role, is_active, created_at, updated_at
		 FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FullName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)

	if err != nil || !user.IsActive || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		h.recordFailure(clientIP)
		services.LogAudit(h.DB, services.AuditEntry{
			UserEmail:        email,
			UserRole:         "UNKNOWN",
			Action:           "LOGIN_FAILED",
			EntityType:       "AUTH",
			EntityIdentifier: email,
			Description:      "Failed login attempt",
			IPAddress:        clientIP,
		})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate random session token ID
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize session"})
		return
	}
	sessionTokenID := hex.EncodeToString(rawBytes)
	expiresAt := time.Now().Add(12 * time.Hour)

	_, err = h.DB.Exec(
		`INSERT INTO user_sessions (session_token_id, user_id, ip_address, user_agent, expires_at)
		 VALUES (?, ?, ?, ?, ?)`,
		sessionTokenID, user.ID, clientIP, c.Request.UserAgent(), expiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to persist session"})
		return
	}

	claims := middleware.SessionClaims{
		UserID:         user.ID,
		SessionTokenID: sessionTokenID,
		Role:           user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedJWT, err := token.SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sign session token"})
		return
	}

	h.clearFailures(clientIP)

	secureCookie := h.Cfg.AppEnv == "production"
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(middleware.SessionCookieName, signedJWT, 12*3600, "/", "", secureCookie, true)

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "LOGIN_SUCCESS",
		EntityType:       "AUTH",
		EntityIdentifier: user.Email,
		Description:      "Administrator logged in",
		IPAddress:        clientIP,
	})

	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	user, _ := middleware.GetCurrentUser(c)
	sid, _ := c.Get("sessionTokenID")

	if sidStr, ok := sid.(string); ok && sidStr != "" {
		_, _ = h.DB.Exec("UPDATE user_sessions SET revoked_at = NOW() WHERE session_token_id = ?", sidStr)
	}

	secureCookie := h.Cfg.AppEnv == "production"
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(middleware.SessionCookieName, "", -1, "/", "", secureCookie, true)

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "LOGOUT",
		EntityType:       "AUTH",
		EntityIdentifier: user.Email,
		Description:      "Administrator logged out",
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}
	c.JSON(http.StatusOK, user)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=10"`
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	user, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "New password must be at least 10 characters long"})
		return
	}

	var storedHash string
	if err := h.DB.QueryRow("SELECT password_hash FROM users WHERE id = ?", user.ID).Scan(&storedHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify account"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.CurrentPassword)) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Current password is incorrect"})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash new password"})
		return
	}

	if _, err := h.DB.Exec("UPDATE users SET password_hash = ? WHERE id = ?", string(newHash), user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	// Revoke all other active sessions for security
	sid, _ := c.Get("sessionTokenID")
	if sidStr, ok := sid.(string); ok {
		_, _ = h.DB.Exec(
			"UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = ? AND session_token_id != ? AND revoked_at IS NULL",
			user.ID, sidStr,
		)
	}

	uid := user.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &uid,
		UserEmail:        user.Email,
		UserRole:         user.Role,
		Action:           "CHANGE_PASSWORD",
		EntityType:       "USER",
		EntityIdentifier: user.Email,
		Description:      "User updated their account password",
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}
