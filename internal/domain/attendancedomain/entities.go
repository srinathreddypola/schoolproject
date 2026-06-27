package attendancedomain

import (
	"time"

	"github.com/google/uuid"
)

type SessionStatus string
type AttendanceStatus string

const (
	SessionStatusActive  SessionStatus = "active"
	SessionStatusPending SessionStatus = "pending"
	SessionStatusDeleted SessionStatus = "deleted"
)

const (
	AttendanceStatusPresent AttendanceStatus = "present"
	AttendanceStatusAbsent  AttendanceStatus = "absent"
	AttendanceStatusLate    AttendanceStatus = "late"
	AttendanceStatusOnDuty  AttendanceStatus = "on_duty"
	AttendanceStatusDeleted AttendanceStatus = "deleted"
)

type AttendanceSession struct {
	ID             uuid.UUID
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	TimetableID    uuid.UUID
	ClassSectionID uuid.UUID
	SubjectID      uuid.UUID
	PeriodID       uuid.UUID
	Date           time.Time
	Status         SessionStatus
	Marked         bool
	CreatedAt      time.Time
	DeletedAt      *time.Time
}

func (s *AttendanceSession) IsMarked() bool {
	return s.Marked
}

func (s *AttendanceSession) IsDeleted() bool {
	return s.DeletedAt != nil
}

func (s *AttendanceSession) IsActive() bool {
	return s.Status == SessionStatusActive
}

type AttendanceRecord struct {
	ID               uuid.UUID
	InstitutionID    uuid.UUID
	BranchID         uuid.UUID
	SessionID        uuid.UUID
	StudentUserID    uuid.UUID
	AttendanceStatus AttendanceStatus
	Remarks          *string
	MarkedBy         uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

func (r *AttendanceRecord) IsDeleted() bool {
	return r.DeletedAt != nil
}

func (r *AttendanceRecord) IsPresent() bool {
	return r.AttendanceStatus == AttendanceStatusPresent
}
