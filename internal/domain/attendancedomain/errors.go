package attendancedomain

import "errors"

var (
	// session errors
	ErrSessionNotFound      = errors.New("attendance session not found")
	ErrSessionAlreadyExists = errors.New("attendance session already exists")
	ErrSessionDeleted       = errors.New("attendance session is deleted")
	ErrSessionAlreadyMarked = errors.New("attendance session already marked")
	ErrSessionNotActive     = errors.New("attendance session is not active")
	ErrInvalidSessionID     = errors.New("invalid session id")
	ErrInvalidSessionStatus = errors.New("invalid session status")
	ErrInvalidDate          = errors.New("invalid date")

	// record errors
	ErrRecordNotFound          = errors.New("attendance record not found")
	ErrRecordAlreadyExists     = errors.New("attendance record already exists for this student")
	ErrRecordDeleted           = errors.New("attendance record is deleted")
	ErrInvalidRecordID         = errors.New("invalid record id")
	ErrInvalidAttendanceStatus = errors.New("invalid attendance status")
	ErrRemarksToolong          = errors.New("remarks must not exceed 30 characters")
	ErrStudentNotInSection     = errors.New("student does not belong to this class section")
	ErrUnauthorizedMarking     = errors.New("only assigned faculty can mark attendance")
)
