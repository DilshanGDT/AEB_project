package services

import (
	"database/sql"
	"encoding/json"
	"log"
)

type AuditEntry struct {
	UserID           *uint64
	UserEmail        string
	UserRole         string
	Action           string
	EntityType       string
	EntityIdentifier string
	Description      string
	OldValues        interface{}
	NewValues        interface{}
	IPAddress        string
}

func LogAudit(db *sql.DB, entry AuditEntry) {
	var oldJSON interface{}
	if entry.OldValues != nil {
		if b, err := json.Marshal(entry.OldValues); err == nil {
			oldJSON = string(b)
		}
	}

	var newJSON interface{}
	if entry.NewValues != nil {
		if b, err := json.Marshal(entry.NewValues); err == nil {
			newJSON = string(b)
		}
	}

	_, err := db.Exec(
		`INSERT INTO audit_logs
		 (user_id, user_email, user_role, action, entity_type, entity_identifier, description, old_values, new_values, ip_address)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.UserID,
		entry.UserEmail,
		entry.UserRole,
		entry.Action,
		entry.EntityType,
		entry.EntityIdentifier,
		entry.Description,
		oldJSON,
		newJSON,
		entry.IPAddress,
	)
	if err != nil {
		log.Printf("WARNING: Failed to write audit log (%s): %v", entry.Action, err)
	}
}
