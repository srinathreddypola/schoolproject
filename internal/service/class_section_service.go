package service

import (
	"context"
	"imsdemo/internal/api/response"
	classsectiondomain "imsdemo/internal/domain/classsectionldomain"
)

type ClassSectionService struct {
}

func NewClassSectionService() *ClassSectionService {
	return &ClassSectionService{}
}

func (service *ClassSectionService) CreateClassSection(ctx context.Context, params *CreateClassSectionParams) (*classsectiondomain.ClassSection, error) {
	return nil, nil
}

func (service *ClassSectionService) GetClassSectionByID(ctx context.Context, id string) (*classsectiondomain.ClassSection, error) {
	return nil, nil
}

func (service *ClassSectionService) GetClassSections(ctx context.Context, params *GetClassSectionsParams) (*classsectiondomain.ClassSection, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *ClassSectionService) UpdateClassSection(ctx context.Context, params *UpdateClassSectionParams) (*classsectiondomain.ClassSection, error) {
	return nil, nil
}

func (service *ClassSectionService) DeleteClassSection(ctx context.Context, id string) error {
	return nil
}

//venue related

func (service *ClassSectionService) AssignVenue(ctx context.Context, params *AssignVenueParams) error {
	return nil
}

func (service *ClassSectionService) RemoveVenue(ctx context.Context, params *RemoveVenueParams) error {
	return nil
}

func (service *ClassSectionService) GetClassSectionVenues(ctx context.Context, params *GetClassSectionVenuesParams) (*classsectiondomain.ClassSectionVenue, error) {
	return nil, nil
}
