package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/timetabledomain"
)

type TimetableService struct {
}

func NewTimetableService() *TimetableService {
	return &TimetableService{}
}

//

func (service *TimetableService) CreateTimetable(ctx context.Context, params *CreateTimetableParams) (*timetabledomain.Timetable, error) {
	return nil, nil
}

func (service *TimetableService) GetTimetableByID(ctx context.Context, id string) (*timetabledomain.Timetable, error) {
	return nil, nil
}

func (service *TimetableService) GetTimetables(ctx context.Context, params *GetTimetablesParams) (*timetabledomain.Timetable, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *TimetableService) UpdateTimetable(ctx context.Context, params *UpdateTimetableParams) (*timetabledomain.Timetable, error) {
	return nil, nil
}

func (service *TimetableService) UpdateTimetableStatus(ctx context.Context, params *UpdateTimetableStatusParams) error {
	return nil
}
