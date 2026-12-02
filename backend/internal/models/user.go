package models

import "time"

const (
	RoleMasterAdmin        = "MASTER_ADMIN"
	RoleAEDHandler         = "AED_HANDLER"
	RoleDeputyRegistrar    = "DEPUTY_REGISTRAR"
	RoleAssistantRegistrar = "ASSISTANT_REGISTRAR"
	RoleBursar             = "BURSAR"
)

type User struct {
	ID           uint64    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never expose password hashes in JSON
	FullName     string    `json:"full_name"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedBy    *uint64   `json:"created_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func IsValidRole(role string) bool {
	switch role {
	case RoleMasterAdmin, RoleAEDHandler, RoleDeputyRegistrar, RoleAssistantRegistrar, RoleBursar:
		return true
	default:
		return false
	}
}
