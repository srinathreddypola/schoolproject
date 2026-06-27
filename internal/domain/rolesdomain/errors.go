package rolesdomain

import "errors"

var (
	ErrRoleNotFound      = errors.New("role not found")
	ErrRoleAlreadyExists = errors.New("role already exists")
	ErrRoleDeleted       = errors.New("role is deleted")
	ErrInvalidRoleID     = errors.New("invalid role id")
	ErrSystemRoleModify  = errors.New("system role cannot be modified")
	ErrSystemRoleDelete  = errors.New("system role cannot be deleted")
	ErrRoleNameTaken     = errors.New("role name already taken for this institution")
)
