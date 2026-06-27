package perioddomain

import "errors"

var (
	ErrPeriodNotFound      = errors.New("period not found")
	ErrPeriodAlreadyExists = errors.New("period already exists")
	ErrPeriodDeleted       = errors.New("period is deleted")
	ErrPeriodSuspended     = errors.New("period is suspended")
	ErrInvalidPeriodID     = errors.New("invalid period id")
	ErrInvalidPeriodStatus = errors.New("invalid period status")
	ErrInvalidTimeFormat   = errors.New("invalid time format, expected HH:MM")
	ErrEndTimeBeforeStart  = errors.New("end time must be after start time")
	ErrPeriodOverlap       = errors.New("period overlaps with existing period")
	ErrBreakTypeRequired   = errors.New("break type is required when is_break is true")
	ErrBreakTypeNotAllowed = errors.New("break type must be empty when is_break is false")
	ErrInvalidBreakType    = errors.New("invalid break type")
)
