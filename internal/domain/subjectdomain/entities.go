package subjectdomain

import (
	"time"

	"github.com/google/uuid"
)

type SubjectStatus string

const (
	SubjectStatusActive    SubjectStatus = "active"
	SubjectStatusPending   SubjectStatus = "pending"
	SubjectStatusSuspended SubjectStatus = "suspended"
	SubjectStatusDeleted   SubjectStatus = "deleted"
)

type Subject struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      uuid.UUID
	DepartmentID  uuid.UUID
	Code          string
	Name          string
	Credits       int
	IsLab         bool
	Status        SubjectStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (s *Subject) IsActive() bool {
	return s.Status == SubjectStatusActive
}

func (s *Subject) IsDeleted() bool {
	return s.DeletedAt != nil
}

func (s *Subject) IsLabSubject() bool {
	return s.IsLab
}
