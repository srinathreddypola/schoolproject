package classsectiondomain

import (
	"time"

	"github.com/google/uuid"
)

type ClassSection struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      uuid.UUID
	DepartmentID  uuid.UUID
	YearNumber    int
	Capacity      int
	CreatedAt     time.Time
	DeletedAt     *time.Time
}

func (cs *ClassSection) IsDeleted() bool {
	return cs.DeletedAt != nil
}

type ClassSectionVenue struct {
	ID             uuid.UUID
	ClassSectionID uuid.UUID
	VenueID        uuid.UUID
	PeriodID       uuid.UUID
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

func (csv *ClassSectionVenue) IsDeleted() bool {
	return csv.DeletedAt != nil
}
