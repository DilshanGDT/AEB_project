package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/crypto/bcrypt"

	"aeb-project/backend/internal/middleware"
	"aeb-project/backend/internal/models"
	"aeb-project/backend/internal/services"
)

type UserHandler struct {
	DB        *sql.DB
	Sanitizer *bluemonday.Policy
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{
		DB:        db,
		Sanitizer: bluemonday.StrictPolicy(),
	}
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	rows, err := h.DB.Query(
		`SELECT id, email, full_name, role, is_active, created_by, created_at, updated_at
		 FROM users ORDER BY id ASC`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load users"})
		return
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.CreatedBy, &u.CreatedAt, &u.UpdatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user records"})
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading user records"})
		return
	}

	c.JSON(http.StatusOK, users)
}

type createUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=10"`
	FullName string `json:"full_name" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	admin, _ := middleware.GetCurrentUser(c)

	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user payload (password must be at least 10 characters)"})
		return
	}

	if !models.IsValidRole(req.Role) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role specified"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	fullName := strings.TrimSpace(h.Sanitizer.Sanitize(req.FullName))
	if fullName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Full name is required"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	res, err := h.DB.Exec(
		`INSERT INTO users (email, password_hash, full_name, role, is_active, created_by)
		 VALUES (?, ?, ?, ?, TRUE, ?)`,
		email, string(hash), fullName, req.Role, admin.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"error": "A user with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	newID, _ := res.LastInsertId()
	var created models.User
	_ = h.DB.QueryRow(
		`SELECT id, email, full_name, role, is_active, created_by, created_at, updated_at
		 FROM users WHERE id = ?`, newID,
	).Scan(&created.ID, &created.Email, &created.FullName, &created.Role, &created.IsActive, &created.CreatedBy, &created.CreatedAt, &created.UpdatedAt)

	adminID := admin.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &adminID,
		UserEmail:        admin.Email,
		UserRole:         admin.Role,
		Action:           "CREATE_USER",
		EntityType:       "USER",
		EntityIdentifier: created.Email,
		Description:      "Created staff account with role " + created.Role,
		NewValues:        created,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusCreated, created)
}

type updateUserRequest struct {
	FullName *string `json:"full_name"`
	Role     *string `json:"role"`
	IsActive *bool   `json:"is_active"`
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	admin, _ := middleware.GetCurrentUser(c)

	targetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var existing models.User
	err = h.DB.QueryRow(
		`SELECT id, email, full_name, role, is_active, created_by, created_at, updated_at
		 FROM users WHERE id = ?`, targetID,
	).Scan(&existing.ID, &existing.Email, &existing.FullName, &existing.Role, &existing.IsActive, &existing.CreatedBy, &existing.CreatedAt, &existing.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid update payload"})
		return
	}

	newFullName := existing.FullName
	if req.FullName != nil {
		sanitized := strings.TrimSpace(h.Sanitizer.Sanitize(*req.FullName))
		if sanitized == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Full name cannot be empty"})
			return
		}
		newFullName = sanitized
	}

	newRole := existing.Role
	if req.Role != nil {
		if !models.IsValidRole(*req.Role) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role specified"})
			return
		}
		if existing.ID == admin.ID && *req.Role != models.RoleMasterAdmin {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot remove your own MASTER_ADMIN role"})
			return
		}
		newRole = *req.Role
	}

	newIsActive := existing.IsActive
	if req.IsActive != nil {
		if existing.ID == admin.ID && !*req.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot deactivate your own MASTER_ADMIN account"})
			return
		}
		newIsActive = *req.IsActive
	}

	_, err = h.DB.Exec(
		"UPDATE users SET full_name = ?, role = ?, is_active = ? WHERE id = ?",
		newFullName, newRole, newIsActive, targetID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	// Immediately revoke all sessions if user was deactivated
	if !newIsActive {
		_, _ = h.DB.Exec("UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = ? AND revoked_at IS NULL", targetID)
	}

	var updated models.User
	_ = h.DB.QueryRow(
		`SELECT id, email, full_name, role, is_active, created_by, created_at, updated_at
		 FROM users WHERE id = ?`, targetID,
	).Scan(&updated.ID, &updated.Email, &updated.FullName, &updated.Role, &updated.IsActive, &updated.CreatedBy, &updated.CreatedAt, &updated.UpdatedAt)

	adminID := admin.ID
	services.LogAudit(h.DB, services.AuditEntry{
		UserID:           &adminID,
		UserEmail:        admin.Email,
		UserRole:         admin.Role,
		Action:           "UPDATE_USER",
		EntityType:       "USER",
		EntityIdentifier: updated.Email,
		Description:      "Updated staff account details/permissions",
		OldValues:        existing,
		NewValues:        updated,
		IPAddress:        c.ClientIP(),
	})

	c.JSON(http.StatusOK, updated)
}
