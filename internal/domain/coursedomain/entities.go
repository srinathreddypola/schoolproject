package coursedomain

import (
	"time"

	"github.com/google/uuid"
)

type CourseStatus string

const (
	CourseStatusActive    CourseStatus = "active"
	CourseStatusPending   CourseStatus = "pending"
	CourseStatusSuspended CourseStatus = "suspended"
	CourseStatusDeleted   CourseStatus = "deleted"
)

type Course struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	DepartmentID  uuid.UUID
	Name          string
	DurationYears int
	Status        CourseStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (c *Course) IsActive() bool {
	return c.Status == CourseStatusActive
}

func (c *Course) IsDeleted() bool {
	return c.Status == CourseStatusDeleted
}
