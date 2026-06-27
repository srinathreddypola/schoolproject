package coursedomain

import "errors"

var (
	ErrCourseNotFound       = errors.New("course not found")
	ErrCourseAlreadyExists  = errors.New("course already exists")
	ErrCourseDeleted        = errors.New("course is deleted")
	ErrCourseSuspended      = errors.New("course is suspended")
	ErrInvalidCourseID      = errors.New("invalid course id")
	ErrInvalidCourseStatus  = errors.New("invalid course status")
	ErrInvalidDepartmentID  = errors.New("invalid department id")
	ErrDepartmentNotFound   = errors.New("department not found")
	ErrInvalidDurationYears = errors.New("invalid course duration")
)
