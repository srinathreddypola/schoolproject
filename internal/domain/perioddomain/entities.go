package perioddomain

import (
	"time"

	"github.com/google/uuid"
)

type PeriodStatus string
type BreakType string

const (
	PeriodStatusActive    PeriodStatus = "active"
	PeriodStatusPending   PeriodStatus = "pending"
	PeriodStatusSuspended PeriodStatus = "suspended"
	PeriodStatusDeleted   PeriodStatus = "deleted"
)

const (
	BreakTypeLunch      BreakType = "lunch"
	BreakTypeRecess     BreakType = "recess"
	BreakTypeShortBreak BreakType = "short_break"
)

type Period struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	StartTime     string // "09:00" format
	EndTime       string // "10:00" format
	IsBreak       bool
	BreakType     *BreakType // nil when IsBreak is false
	Status        PeriodStatus
	CreatedAt     time.Time
	DeletedAt     *time.Time
}

func (p *Period) IsActive() bool {
	return p.Status == PeriodStatusActive
}

func (p *Period) IsDeleted() bool {
	return p.DeletedAt != nil
}

func (p *Period) IsBreakPeriod() bool {
	return p.IsBreak
}
