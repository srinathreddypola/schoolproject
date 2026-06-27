package institutiondomain

import (
	"imsdemo/internal/domain"
	"time"

	"github.com/google/uuid"
)

type InstitutionType string

type InstitutionStatus string

type InstitutionPlan string

const (
	TypeSchool     InstitutionType = "school"
	TypeCollege    InstitutionType = "college"
	TypeUniversity InstitutionType = "university"
)

const (
	StatusPending   InstitutionStatus = "pending"
	StatusActive    InstitutionStatus = "active"
	StatusSuspended InstitutionStatus = "suspended"
	StatusDeleted   InstitutionStatus = "deleted"
)

const (
	PLanFree   InstitutionPlan = "free"
	PlanPlus   InstitutionPlan = "plus"
	PlanMax    InstitutionPlan = "max"
	PlanProMax InstitutionPlan = "promax"
)

type Institution struct {
	ID        uuid.UUID
	Code      string
	Name      string
	Type      InstitutionType
	Email     string
	Phone     string
	Address   domain.Address
	LogoURL   string
	Status    InstitutionStatus
	Plan      InstitutionPlan
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Metadata  map[string]interface{}
}

func (inst *Institution) IsDeleted() bool {
	return inst.DeletedAt == nil
}
