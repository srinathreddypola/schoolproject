package service

import (
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/institutiondomain"

	"github.com/google/uuid"
)

type CreateInstitutionParams struct {
	Code     string
	Name     string
	Type     institutiondomain.InstitutionType
	Email    string
	Phone    string
	Address  domain.Address
	LogoURL  string
	Metadata map[string]interface{}
}

type UpdateInstitutionParams struct {
	ID       uuid.UUID
	Name     string
	Type     institutiondomain.InstitutionType
	Email    string
	Phone    string
	Address  domain.Address
	LogoURL  string
	Metadata map[string]interface{}
}

type RetrieveInstitutionByIdParams struct {
}

type UpdateInstitutionStatusParams struct {
	ID     uuid.UUID
	Status institutiondomain.InstitutionStatus
}

type UpgradeInstitutionPlanParams struct {
	ID   uuid.UUID
	Plan institutiondomain.InstitutionPlan
}

type DeleteInstitutionByIdParams struct {
}

type GetInstitutionByCodeParams struct {
}

type GetInstitutionsParams struct {
	Status     *institutiondomain.InstitutionStatus
	Type       *institutiondomain.InstitutionType
	City       *string
	Pagination CursorPaginationParams
}
