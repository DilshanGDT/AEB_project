package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuditHandler struct {
	DB *sql.DB
}

func NewAuditHandler(db *sql.DB) *AuditHandler {
	return &AuditHandler{DB: db}
}

type auditLogResponseItem struct {
	ID               uint64           `json:"id"`
	UserEmail        string           `json:"user_email"`
	UserRole         string           `json:"user_role"`
	Action           string           `json:"action"`
	EntityType       string           `json:"entity_type"`
	EntityIdentifier string           `json:"entity_identifier"`
	Description      string           `json:"description"`
	OldValues        *json.RawMessage `json:"old_values"`
	NewValues        *json.RawMessage `json:"new_values"`
	IPAddress        *string          `json:"ip_address"`
	CreatedAt        time.Time        `json:"created_at"`
}

func (h *AuditHandler) ListAuditLogs(c *gin.Context) {
	whereClauses := make([]string, 0)
	args := make([]interface{}, 0)

	if uEmail := strings.TrimSpace(c.Query("user_email")); uEmail != "" {
		whereClauses = append(whereClauses, "user_email LIKE ?")
		args = append(args, "%"+uEmail+"%")
	}
	if action := strings.TrimSpace(c.Query("action")); action != "" {
		whereClauses = append(whereClauses, "action = ?")
		args = append(args, action)
	}
	if entityType := strings.TrimSpace(c.Query("entity_type")); entityType != "" {
		whereClauses = append(whereClauses, "entity_type = ?")
		args = append(args, entityType)
	}
	if entityID := strings.TrimSpace(c.Query("entity_identifier")); entityID != "" {
		whereClauses = append(whereClauses, "entity_identifier LIKE ?")
		args = append(args, "%"+entityID+"%")
	}
	if fromDate := strings.TrimSpace(c.Query("from_date")); fromDate != "" {
		whereClauses = append(whereClauses, "DATE(created_at) >= ?")
		args = append(args, fromDate)
	}
	if toDate := strings.TrimSpace(c.Query("to_date")); toDate != "" {
		whereClauses = append(whereClauses, "DATE(created_at) <= ?")
		args = append(args, toDate)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	limit := 25
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	offset := (page - 1) * limit

	var total int
	countQuery := "SELECT COUNT(*) FROM audit_logs" + whereSQL
	if err := h.DB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count audit logs"})
		return
	}

	dataQuery := `SELECT id, user_email, user_role, action, entity_type, entity_identifier,
	                     description, old_values, new_values, ip_address, created_at
	              FROM audit_logs` + whereSQL + ` ORDER BY id DESC LIMIT ? OFFSET ?`

	queryArgs := append(args, limit, offset)
	rows, err := h.DB.Query(dataQuery, queryArgs...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load audit logs"})
		return
	}
	defer rows.Close()

	items := make([]auditLogResponseItem, 0)
	for rows.Next() {
		var item auditLogResponseItem
		var oldStr, newStr, ipStr sql.NullString
		if err := rows.Scan(
			&item.ID, &item.UserEmail, &item.UserRole, &item.Action, &item.EntityType,
			&item.EntityIdentifier, &item.Description, &oldStr, &newStr, &ipStr, &item.CreatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse audit log entry"})
			return
		}
		if oldStr.Valid && oldStr.String != "" {
			raw := json.RawMessage(oldStr.String)
			item.OldValues = &raw
		}
		if newStr.Valid && newStr.String != "" {
			raw := json.RawMessage(newStr.String)
			item.NewValues = &raw
		}
		if ipStr.Valid {
			item.IPAddress = &ipStr.String
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading audit logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"limit": limit,
		"items": items,
	})
}
