package departmentdomain

import (
	"time"

	"github.com/google/uuid"
)

type DepartmentStatus string

const (
	DepartmentStatusActive    DepartmentStatus = "active"
	DepartmentStatusPending   DepartmentStatus = "pending"
	DepartmentStatusSuspended DepartmentStatus = "suspended"
	DepartmentStatusDeleted   DepartmentStatus = "deleted"
)

type Department struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	Name          string
	Code          string
	HODUserID     *uuid.UUID // optional — assigned later
	Status        DepartmentStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (d *Department) IsActive() bool {
	return d.Status == DepartmentStatusActive
}

func (d *Department) IsDeleted() bool {
	return d.Status == DepartmentStatusDeleted
}

func (d *Department) HasHOD() bool {
	return d.HODUserID != nil
}
