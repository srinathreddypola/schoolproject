package venuedomain

import "errors"

var (
	ErrVenueNotFound      = errors.New("venue not found")
	ErrVenueAlreadyExists = errors.New("venue already exists")
	ErrVenueDeleted       = errors.New("venue is deleted")
	ErrVenueIdle          = errors.New("venue is idle")
	ErrInvalidVenueID     = errors.New("invalid venue id")
	ErrInvalidRoomType    = errors.New("invalid room type")
	ErrInvalidVenueStatus = errors.New("invalid venue status")
	ErrRoomNumberTaken    = errors.New("room number already exists in this branch")
)
