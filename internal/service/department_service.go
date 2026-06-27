package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/departmentdomain"
)

type DepartmentService struct {
}

func NewDepartmentService() *DepartmentService {
	return &DepartmentService{}
}

func (service *DepartmentService) CreateDepartment(ctx context.Context, params *CreateDepartmentParams) (*departmentdomain.Department, error) {
	return nil, nil
}

func (service *DepartmentService) GetDepartmentByID(ctx context.Context, id string) (*departmentdomain.Department, error) {
	return nil, nil
}

func (service *DepartmentService) GetDepartments(ctx context.Context, params *GetDepartmentsParams) (*departmentdomain.Department, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *DepartmentService) UpdateDepartment(ctx context.Context, params *UpdateDepartmentParams) (*departmentdomain.Department, error) {
	return nil, nil
}

func (service *DepartmentService) UpdateDepartmentStatus(ctx context.Context, params *UpdateDepartmentStatusParams) error {
	return nil
}

func (service *DepartmentService) AssignHOD(ctx context.Context, params *AssignHODParams) error {
	return nil
}
