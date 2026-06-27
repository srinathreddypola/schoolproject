package subjectdomain

import "errors"

var (
	ErrSubjectNotFound      = errors.New("subject not found")
	ErrSubjectAlreadyExists = errors.New("subject already exists")
	ErrSubjectDeleted       = errors.New("subject is deleted")
	ErrSubjectSuspended     = errors.New("subject is suspended")
	ErrInvalidSubjectID     = errors.New("invalid subject id")
	ErrInvalidSubjectStatus = errors.New("invalid subject status")
	ErrSubjectCodeTaken     = errors.New("subject code already taken in this course")
	ErrInvalidCredits       = errors.New("credits must be between 1 and 20")
	ErrInvalidCourseID      = errors.New("invalid course id")
	ErrCourseNotFound       = errors.New("course not found")
)
