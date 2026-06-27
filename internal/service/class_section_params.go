package service

import (
	"github.com/google/uuid"
)

type CreateClassSectionParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      uuid.UUID
	DepartmentID  uuid.UUID
	YearNumber    int
	Capacity      int
}

type UpdateClassSectionParams struct {
	ID           uuid.UUID
	CourseID     uuid.UUID
	DepartmentID uuid.UUID
	YearNumber   int
	Capacity     int
}

type GetClassSectionsParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      *uuid.UUID
	DepartmentID  *uuid.UUID
	YearNumber    *int
	Pagination    CursorPaginationParams
}

// venue assignment
type AssignVenueParams struct {
	ClassSectionID uuid.UUID
	VenueID        uuid.UUID
	PeriodID       uuid.UUID
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
}

type RemoveVenueParams struct {
	ClassSectionID uuid.UUID
	VenueID        uuid.UUID
	PeriodID       uuid.UUID
}

type GetClassSectionVenuesParams struct {
	ClassSectionID uuid.UUID
	BranchID       uuid.UUID
	PeriodID       *uuid.UUID
}
