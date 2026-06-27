package rolesdomain

import (
	"time"

	"github.com/google/uuid"
)

type RoleMetadata map[string]interface{}

type Role struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	Name          string
	Description   string
	IsSysRole     bool
	Metadata      RoleMetadata
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

// IsSystemRole checks if role is a system defined role
func (r *Role) IsSystemRole() bool {
	return r.IsSysRole
}

// IsDeleted checks if role is soft deleted
func (r *Role) IsDeleted() bool {
	return r.DeletedAt != nil
}
