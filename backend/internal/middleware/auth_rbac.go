package middleware

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"aeb-project/backend/configs"
	"aeb-project/backend/internal/models"
)

const SessionCookieName = "aed_session"

type SessionClaims struct {
	UserID         uint64 `json:"uid"`
	SessionTokenID string `json:"sid"`
	Role           string `json:"role"`
	jwt.RegisteredClaims
}

func RequireAuth(db *sql.DB, cfg *configs.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := c.Cookie(SessionCookieName)
		if err != nil || tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			return
		}

		claims := &SessionClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid || claims.SessionTokenID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired session"})
			return
		}

		var user models.User
		err = db.QueryRow(
			`SELECT u.id, u.email, u.full_name, u.role, u.is_active, u.created_at, u.updated_at
			 FROM user_sessions s
			 JOIN users u ON u.id = s.user_id
			 WHERE s.session_token_id = ?
			   AND s.revoked_at IS NULL
			   AND s.expires_at > NOW()`,
			claims.SessionTokenID,
		).Scan(&user.ID, &user.Email, &user.FullName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)

		if err != nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session revoked or user inactive"})
			return
		}

		c.Set("currentUser", user)
		c.Set("sessionTokenID", claims.SessionTokenID)
		c.Next()
	}
}

func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		val, exists := c.Get("currentUser")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			return
		}

		user, ok := val.(models.User)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid user context"})
			return
		}

		if _, permitted := roleSet[user.Role]; !permitted {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "You do not have permission to perform this action"})
			return
		}

		c.Next()
	}
}

func GetCurrentUser(c *gin.Context) (models.User, bool) {
	val, exists := c.Get("currentUser")
	if !exists {
		return models.User{}, false
	}
	user, ok := val.(models.User)
	return user, ok
}
