package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/rolesdomain"
	"imsdemo/internal/domain/userdomain"
)

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

func (service *UserService) CreateUser(ctx context.Context, params *CreateUserParams) (*userdomain.User, error) {
	return nil, nil
}

func (service *UserService) GetUserById(ctx context.Context, id string) (*userdomain.User, error) {
	return nil, nil
}

func (service *UserService) GetUsers(ctx context.Context, params *GetUsersParams) (*userdomain.User, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *UserService) UpdateUser(ctx context.Context, params *UpdateUserParams) (*userdomain.User, error) {
	return nil, nil
}

func (service *UserService) UpdateUserStatus(ctx context.Context, params *UpdateUserStatusParams) error {
	return nil
}

func (service *UserService) UpdateUserRole(ctx context.Context, params *UpdateUserRoleParams) {

}

func (service *UserService) DeleteUserById(ctx context.Context, params *DeleteUserByIdParams) {

}

func (service *UserService) HardeleteUserById(ctx context.Context, params *HardeleteUserParams) {

}

// user roles releted

func (service *UserService) AssignRole(ctx context.Context, params *AssignRoleParams) error {
	return nil
}

func (service *UserService) RevokeRole(ctx context.Context, params *RevokeRoleParams) error {
	return nil
}

func (service *UserService) GetUserRoles(ctx context.Context, params *GetUserRolesParams) (*rolesdomain.Role, error) {
	return nil, nil
}
