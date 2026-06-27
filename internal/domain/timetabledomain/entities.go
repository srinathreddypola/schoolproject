package timetabledomain

import (
	"time"

	"github.com/google/uuid"
)

type TimetableStatus string
type DayOfWeek string

const (
	TimetableStatusActive    TimetableStatus = "active"
	TimetableStatusPending   TimetableStatus = "pending"
	TimetableStatusSuspended TimetableStatus = "suspended"
	TimetableStatusDeleted   TimetableStatus = "deleted"
)

const (
	DayMonday    DayOfWeek = "monday"
	DayTuesday   DayOfWeek = "tuesday"
	DayWednesday DayOfWeek = "wednesday"
	DayThursday  DayOfWeek = "thursday"
	DayFriday    DayOfWeek = "friday"
	DaySaturday  DayOfWeek = "saturday"
	DaySunday    DayOfWeek = "sunday"
)

type Timetable struct {
	ID             uuid.UUID
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	ClassSectionID uuid.UUID
	SubjectID      uuid.UUID
	FacultyUserID  uuid.UUID
	VenueID        uuid.UUID
	DayOfWeek      DayOfWeek
	Status         TimetableStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

func (t *Timetable) IsActive() bool {
	return t.Status == TimetableStatusActive
}

func (t *Timetable) IsDeleted() bool {
	return t.DeletedAt != nil
}
