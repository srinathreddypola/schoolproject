package service

import (
	"imsdemo/internal/domain/userdomain"

	"github.com/google/uuid"
)

type GetUserIdParams struct {
}

type UpdateUserRoleParams struct {
}

type DeleteUserByIdParams struct {
}

type HardeleteUserParams struct {
}

type CreateUserParams struct {
	InstitutionID  uuid.UUID
	BranchID       uuid.UUID
	Email          string
	PhoneNumber    string
	FirstName      string
	LastName       string
	ProfilePicURL  string
	Metadata       userdomain.UserMetadata
	ClassSectionID *uuid.UUID
}

type UpdateUserParams struct {
	ID            uuid.UUID
	FirstName     string
	LastName      string
	PhoneNumber   string
	ProfilePicURL string
	Metadata      userdomain.UserMetadata
}

type UpdateUserStatusParams struct {
	ID     uuid.UUID
	Status userdomain.UserStatus
}

type GetUsersParams struct {
	InstitutionID   uuid.UUID
	BranchID        uuid.UUID
	Status          *userdomain.UserStatus
	IsEmailVerified *bool
	IsPhoneVerified *bool
	Pagination      CursorPaginationParams
}

///roles

type AssignRoleParams struct {
	UserID        uuid.UUID
	RoleID        uuid.UUID
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	AssignedBy    uuid.UUID // admin user id from JWT
}

type RevokeRoleParams struct {
	UserID    uuid.UUID
	RoleID    uuid.UUID
	RevokedBy uuid.UUID // admin user id from JWT
}

type GetUserRolesParams struct {
	UserID     uuid.UUID
	BranchID   uuid.UUID
	ActiveOnly *bool // nil = all, true = active only, false = revoked only
}
