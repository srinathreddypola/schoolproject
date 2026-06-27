package service

import (
	"imsdemo/internal/domain/perioddomain"

	"github.com/google/uuid"
)

type CreatePeriodParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	StartTime     string
	EndTime       string
	IsBreak       bool
	BreakType     *perioddomain.BreakType
}

type UpdatePeriodParams struct {
	ID        uuid.UUID
	StartTime string
	EndTime   string
	IsBreak   bool
	BreakType *perioddomain.BreakType
}

type UpdatePeriodStatusParams struct {
	ID     uuid.UUID
	Status perioddomain.PeriodStatus
}

type GetPeriodsParams struct {
	InstitutionID uuid.UUID
	BranchID      uuid.UUID
	IsBreak       *bool
	BreakType     *perioddomain.BreakType
	Status        *perioddomain.PeriodStatus
	Pagination    CursorPaginationParams
}
