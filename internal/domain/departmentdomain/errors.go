package departmentdomain

import "errors"

var (
	ErrDepartmentNotFound      = errors.New("department not found")
	ErrDepartmentAlreadyExists = errors.New("department already exists")
	ErrDepartmentDeleted       = errors.New("department is deleted")
	ErrDepartmentSuspended     = errors.New("department is suspended")
	ErrInvalidDepartmentID     = errors.New("invalid department id")
	ErrInvalidDepartmentStatus = errors.New("invalid department status")
	ErrDepartmentCodeTaken     = errors.New("department code already taken in this branch")
	ErrInvalidHODUserID        = errors.New("invalid hod user id")
	ErrHODUserNotFound         = errors.New("hod user not found")
)
