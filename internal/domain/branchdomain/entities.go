package branchdomain

import (
	"imsdemo/internal/domain"
	"time"

	"github.com/google/uuid"
)

type BranchStatus string

const (
	StatusActive    BranchStatus = "active"
	StatusSuspended BranchStatus = "suspended"
	StatusDeleted   BranchStatus = "deleted"
)

type Branch struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	Code          string
	Name          string
	Email         string
	Phone         string
	Address       domain.Address
	LogoURL       string
	Status        BranchStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}
