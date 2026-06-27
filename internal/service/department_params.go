package service

import (
	"imsdemo/internal/domain/departmentdomain"

	"github.com/google/uuid"
)

type CreateDepartmentParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	Name          string
	Code          string
	HODUserID     *uuid.UUID // optional
}

type UpdateDepartmentParams struct {
	ID   uuid.UUID
	Name string
	Code string
}

type UpdateDepartmentStatusParams struct {
	ID     uuid.UUID
	Status departmentdomain.DepartmentStatus
}

type AssignHODParams struct {
	ID        uuid.UUID
	HODUserID uuid.UUID
}

type GetDepartmentsParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	Status        *departmentdomain.DepartmentStatus
	Pagination    CursorPaginationParams
}
