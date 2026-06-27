package userdomain

import "errors"

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserDeleted       = errors.New("user is deleted")
	ErrUserSuspended     = errors.New("user is suspended")
	ErrUserPending       = errors.New("user is pending verification")
	ErrInvalidUserID     = errors.New("invalid user id")
	ErrInvalidUserStatus = errors.New("invalid user status")
	ErrEmailAlreadyTaken = errors.New("email already taken")
	ErrPhoneAlreadyTaken = errors.New("phone number already taken")
	ErrEmailNotVerified  = errors.New("email not verified")
	ErrPhoneNotVerified  = errors.New("phone number not verified")
)

var (
	ErrUserRoleNotFound        = errors.New("user role not found")
	ErrUserRoleAlreadyAssigned = errors.New("role already assigned to user")
	ErrUserRoleAlreadyRevoked  = errors.New("role already revoked")
	ErrCannotRevokeDefaultRole = errors.New("cannot revoke default student role")
	ErrInvalidUserRoleID       = errors.New("invalid user role id")
	ErrUnauthorizedRoleAssign  = errors.New("only admin can assign roles")
)
