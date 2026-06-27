package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/attendancedomain"
)

type AttendanceService struct {
}

func NewAttendanceService() *AttendanceService {
	return &AttendanceService{}
}

func (service *AttendanceService) CreateSession(ctx context.Context, params *CreateSessionParams) (*attendancedomain.AttendanceSession, error) {
	return nil, nil
}

func (service *AttendanceService) GetSessionByID(ctx context.Context, id string) (*attendancedomain.AttendanceSession, error) {
	return nil, nil
}

func (service *AttendanceService) GetSessions(ctx context.Context, params *GetSessionsParams) (*attendancedomain.AttendanceSession, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *AttendanceService) UpdateSessionStatus(ctx context.Context, params *UpdateSessionStatusParams) error {
	return nil
}

//

func (service *AttendanceService) MarkAttendance(ctx context.Context, params *CreateAttendanceRecordParams) (*attendancedomain.AttendanceRecord, error) {
	return nil, nil
}

func (service *AttendanceService) BulkMarkAttendance(ctx context.Context, params *BulkCreateAttendanceRecordParams) error {
	return nil
}

func (service *AttendanceService) UpdateAttendanceRecord(ctx context.Context, params *UpdateAttendanceRecordParams) (*attendancedomain.AttendanceRecord, error) {
	return nil, nil
}

func (service *AttendanceService) GetAttendanceRecordByID(ctx context.Context, id string) (*attendancedomain.AttendanceRecord, error) {
	return nil, nil
}

func (service *AttendanceService) GetAttendanceRecords(ctx context.Context, params *GetAttendanceRecordsParams) (*attendancedomain.AttendanceRecord, *response.CursorMeta, error) {
	return nil, nil, nil
}
