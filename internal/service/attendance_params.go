package service

import (
	"imsdemo/internal/domain/attendancedomain"
	"time"

	"github.com/google/uuid"
)

// session params
type CreateSessionParams struct {
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	TimetableID    uuid.UUID
	ClassSectionID uuid.UUID
	SubjectID      uuid.UUID
	PeriodID       uuid.UUID
	Date           time.Time
}

type UpdateSessionStatusParams struct {
	ID     uuid.UUID
	Status attendancedomain.SessionStatus
}

type GetSessionsParams struct {
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	TimetableID    *uuid.UUID
	ClassSectionID *uuid.UUID
	SubjectID      *uuid.UUID
	PeriodID       *uuid.UUID
	Date           *time.Time
	Marked         *bool
	Status         *attendancedomain.SessionStatus
	Pagination     CursorPaginationParams
}

// record params
type CreateAttendanceRecordParams struct {
	InstitutionID    uuid.UUID
	BranchID         uuid.UUID
	SessionID        uuid.UUID
	StudentUserID    uuid.UUID
	AttendanceStatus attendancedomain.AttendanceStatus
	Remarks          *string
	MarkedBy         uuid.UUID
}

type BulkCreateAttendanceRecordParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	SessionID     uuid.UUID
	MarkedBy      uuid.UUID
	Records       []AttendanceRecordEntry
}

type AttendanceRecordEntry struct {
	StudentUserID    uuid.UUID
	AttendanceStatus attendancedomain.AttendanceStatus
	Remarks          *string
}

type UpdateAttendanceRecordParams struct {
	ID               uuid.UUID
	AttendanceStatus attendancedomain.AttendanceStatus
	Remarks          *string
}

type GetAttendanceRecordsParams struct {
	InstitutionID    uuid.UUID
	BranchID         uuid.UUID
	SessionID        *uuid.UUID
	StudentUserID    *uuid.UUID
	AttendanceStatus *attendancedomain.AttendanceStatus
	MarkedBy         *uuid.UUID
	Pagination       CursorPaginationParams
}
