package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/venuedomain"
)

type VenueService struct {
}

func NewVenueService() *VenueService {
	return &VenueService{}
}

func (service *VenueService) CreateVenue(ctx context.Context, params *CreateVenueParams) (*venuedomain.Venue, error) {
	return nil, nil
}

func (service *VenueService) GetVenueById(ctx context.Context, id string) (*venuedomain.Venue, error) {
	return nil, nil
}

func (service *VenueService) GetVenues(ctx context.Context, params *GetVenuesParams) (*venuedomain.Venue, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *VenueService) UpdateVenue(ctx context.Context, params *UpdateVenueParams) (*venuedomain.Venue, error) {
	return nil, nil
}

func (service *VenueService) UpdateVenueStatus(ctx context.Context, params *UpdateVenueStatusParams) error {
	return nil
}

func (service *VenueService) DeleteVenueById(ctx context.Context, params *DeleteVenueParams) {

}
