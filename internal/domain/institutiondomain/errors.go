package institutiondomain

import (
	"errors"
)

var (
	ErrInstitutionNotFound      = errors.New("institution not found")
	ErrInstitutionAlreadyExists = errors.New("institution already exists")
	ErrInvalidInstitutionType   = errors.New("invalid institution type")
	ErrInvalidInstitutionStatus = errors.New("invalid institution status")
	ErrInstitutionCodeTaken     = errors.New("institution code already taken")
	ErrInstitutionSuspended     = errors.New("institution is suspended")
	ErrInstitutionDeleted       = errors.New("institution is deleted")
	ErrInvalidInstitutionID     = errors.New("invalid institution id")
	ErrInvalidCursorToken       = errors.New("")
)
