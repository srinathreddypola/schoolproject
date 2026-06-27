package venuedomain

import (
	"time"

	"github.com/google/uuid"
)

type RoomType string
type VenueStatus string

const (
	RoomTypeClassroom RoomType = "classroom"
	RoomTypeLab       RoomType = "lab"
	RoomTypeHall      RoomType = "hall"
)

const (
	VenueStatusActive  VenueStatus = "active"
	VenueStatusPending VenueStatus = "pending"
	VenueStatusIdle    VenueStatus = "idle"
	VenueStatusDeleted VenueStatus = "deleted"
)

type Venue struct {
	ID            uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	RoomNumber    string
	RoomType      RoomType
	BuildingName  string
	Floor         int
	Capacity      int
	Status        VenueStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (v *Venue) IsActive() bool {
	return v.Status == VenueStatusActive
}

func (v *Venue) IsDeleted() bool {
	return v.DeletedAt != nil
}
