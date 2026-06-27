package classsectiondomain

import "errors"

var (
	ErrClassSectionNotFound      = errors.New("class section not found")
	ErrClassSectionAlreadyExists = errors.New("class section already exists")
	ErrClassSectionDeleted       = errors.New("class section is deleted")
	ErrInvalidClassSectionID     = errors.New("invalid class section id")
	ErrInvalidYearNumber         = errors.New("year number must be between 1 and 20")
	ErrInvalidCapacity           = errors.New("capacity must be greater than 0")
	ErrClassSectionFull          = errors.New("class section is at full capacity")

	// venue assignment
	ErrVenueAlreadyAssigned     = errors.New("venue already assigned to this period")
	ErrVenueAssignmentNotFound  = errors.New("venue assignment not found")
	ErrVenueAssignmentDeleted   = errors.New("venue assignment already removed")
	ErrInvalidVenueAssignmentID = errors.New("invalid venue assignment id")
	ErrPeriodAlreadyHasVenue    = errors.New("this period already has a venue assigned")
)
