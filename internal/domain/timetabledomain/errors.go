package timetabledomain

import "errors"

var (
	ErrTimetableNotFound      = errors.New("timetable not found")
	ErrTimetableAlreadyExists = errors.New("timetable already exists")
	ErrTimetableDeleted       = errors.New("timetable is deleted")
	ErrTimetableSuspended     = errors.New("timetable is suspended")
	ErrInvalidTimetableID     = errors.New("invalid timetable id")
	ErrInvalidTimetableStatus = errors.New("invalid timetable status")
	ErrInvalidDayOfWeek       = errors.New("invalid day of week")
	ErrFacultyNotFound        = errors.New("faculty user not found")
	ErrFacultyConflict        = errors.New("faculty already assigned to another class at this day and period")
	ErrVenueConflict          = errors.New("venue already assigned to another class at this day and period")
	ErrClassSectionConflict   = errors.New("class section already has a subject assigned at this day and period")
)
