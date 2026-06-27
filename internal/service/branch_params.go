package service

import (
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/branchdomain"

	"github.com/google/uuid"
)

// branchId
type GetBranchByIdParams struct {
}

//Filters

type DeleteBranchParams struct {
}

type CreateBranchParams struct {
	InstitutionID uuid.UUID
	Code          string
	Name          string
	Email         string
	Phone         string
	Address       domain.Address
	LogoURL       string
}

type UpdateBranchParams struct {
	ID      uuid.UUID
	Name    string
	Email   string
	Phone   string
	Address domain.Address
	LogoURL string
}

type UpdateBranchStatusParams struct {
	ID     uuid.UUID
	Status branchdomain.BranchStatus
}

type GetBranchesParams struct {
	InstitutionID uuid.UUID
	Status        *branchdomain.BranchStatus
	City          *string
	Pagination    CursorPaginationParams
}
