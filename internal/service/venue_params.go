package service

import (
	"imsdemo/internal/domain/venuedomain"

	"github.com/google/uuid"
)

type GetVenueByIdParams struct {
}

type UpdateVenueTypeParams struct {
}

type DeleteVenueParams struct {
}

type CreateVenueParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	RoomNumber    string
	RoomType      venuedomain.RoomType
	BuildingName  string
	Floor         int
	Capacity      int
}

type UpdateVenueParams struct {
	ID           uuid.UUID
	RoomNumber   string
	RoomType     venuedomain.RoomType
	BuildingName string
	Floor        int
	Capacity     int
}

type UpdateVenueStatusParams struct {
	ID     uuid.UUID
	Status venuedomain.VenueStatus
}

type GetVenuesParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	RoomType      *venuedomain.RoomType
	Status        *venuedomain.VenueStatus
	BuildingName  *string
	Pagination    CursorPaginationParams
}
