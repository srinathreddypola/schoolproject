package service

import (
	"imsdemo/internal/domain/subjectdomain"

	"github.com/google/uuid"
)

type CreateSubjectParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      uuid.UUID
	DepartmentID  uuid.UUID
	Code          string
	Name          string
	Credits       int
	IsLab         bool
}

type UpdateSubjectParams struct {
	ID           uuid.UUID
	CourseID     uuid.UUID
	DepartmentID uuid.UUID
	Code         string
	Name         string
	Credits      int
	IsLab        bool
}

type UpdateSubjectStatusParams struct {
	ID     uuid.UUID
	Status subjectdomain.SubjectStatus
}

type GetSubjectsParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	CourseID      *uuid.UUID
	DepartmentID  *uuid.UUID
	IsLab         *bool
	Status        *subjectdomain.SubjectStatus
	Pagination    CursorPaginationParams
}
