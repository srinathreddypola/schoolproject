package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/rolesdomain"
)

type RolesService struct {
}

func NewRolesService() *RolesService {
	return &RolesService{}
}

func (service *RolesService) CreateRole(ctx context.Context, params *CreateRoleParams) (*rolesdomain.Role, error) {
	return nil, nil
}

func (service *RolesService) GetRole(ctx context.Context, id string) (*rolesdomain.Role, error) {
	return nil, nil
}

func (service *RolesService) GetRoles(ctx context.Context, params *GetRolesParams) (*rolesdomain.Role, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *RolesService) UpdateRole(ctx context.Context, params *UpdateRoleParams) (*rolesdomain.Role, error) {
	return nil, nil
}

func (service *RolesService) DeleteRole(ctx context.Context, id string) error {
	return nil
}
