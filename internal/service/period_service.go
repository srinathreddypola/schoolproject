package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/perioddomain"
)

type PeriodService struct {
}

func NewPeriodService() *PeriodService {
	return &PeriodService{}
}

func (service *PeriodService) CreatePeriod(ctx context.Context, params *CreatePeriodParams) (*perioddomain.Period, error) {
	return nil, nil
}

func (service *PeriodService) GetPeriodById(ctx context.Context, id string) (*perioddomain.Period, error) {
	return nil, nil
}

func (service *PeriodService) GetPeriods(ctx context.Context, params *GetPeriodsParams) (*perioddomain.Period, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *PeriodService) UpdatePeriod(ctx context.Context, params *UpdatePeriodParams) (*perioddomain.Period, error) {
	return nil, nil
}

func (service *PeriodService) UpdatePeriodStatus(ctx context.Context, params *UpdatePeriodStatusParams) error {
	return nil
}
