package service

import (
	"imsdemo/internal/domain/coursedomain"

	"github.com/google/uuid"
)

type CreateCourseParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	DepartmentID  uuid.UUID
	Name          string
	DurationYears int
}

type UpdateCourseParams struct {
	ID            uuid.UUID
	DepartmentID  uuid.UUID
	Name          string
	DurationYears int
}

type UpdateCourseStatusParams struct {
	ID     uuid.UUID
	Status coursedomain.CourseStatus
}

type GetCoursesParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	DepartmentID  *uuid.UUID
	Status        *coursedomain.CourseStatus
	Pagination    CursorPaginationParams
}
