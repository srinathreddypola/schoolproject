package service

import (
	"imsdemo/internal/domain/rolesdomain"

	"github.com/google/uuid"
)

type CreateRoleParams struct {
	InstitutionID uuid.UUID
	BranchId      uuid.UUID
	Name          string
	Description   string
	Metadata      rolesdomain.RoleMetadata
}

type UpdateRoleParams struct {
	ID          uuid.UUID
	Name        string
	Description string
	Metadata    rolesdomain.RoleMetadata
}

type GetRolesParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	IsSysRole     *bool
	Pagination    CursorPaginationParams
}
