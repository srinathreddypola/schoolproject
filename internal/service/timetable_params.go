package service

import (
	"imsdemo/internal/domain/timetabledomain"

	"github.com/google/uuid"
)

type CreateTimetableParams struct {
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	ClassSectionID uuid.UUID
	SubjectID      uuid.UUID
	FacultyUserID  uuid.UUID
	VenueID        uuid.UUID
	DayOfWeek      timetabledomain.DayOfWeek
}

type UpdateTimetableParams struct {
	ID             uuid.UUID
	ClassSectionID uuid.UUID
	SubjectID      uuid.UUID
	FacultyUserID  uuid.UUID
	VenueID        uuid.UUID
	DayOfWeek      timetabledomain.DayOfWeek
}

type UpdateTimetableStatusParams struct {
	ID     uuid.UUID
	Status timetabledomain.TimetableStatus
}

type GetTimetablesParams struct {
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	ClassSectionID *uuid.UUID
	SubjectID      *uuid.UUID
	FacultyUserID  *uuid.UUID
	VenueID        *uuid.UUID
	DayOfWeek      *timetabledomain.DayOfWeek
	Status         *timetabledomain.TimetableStatus
	Pagination     CursorPaginationParams
}
