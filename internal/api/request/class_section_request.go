package request

type CreateClassSectionRequest struct {
	CourseID     string `json:"course_id"     validate:"required,uuid"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
	YearNumber   int    `json:"year_number"   validate:"required,min=1,max=20"`
	Capacity     int    `json:"capacity"      validate:"required,min=1"`
}

type UpdateClassSectionRequest struct {
	CourseID     string `json:"course_id"     validate:"required,uuid"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
	YearNumber   int    `json:"year_number"   validate:"required,min=1,max=20"`
	Capacity     int    `json:"capacity"      validate:"required,min=1"`
}

type GetClassSectionsRequest struct {
	CourseID     string `query:"course_id"     validate:"omitempty,uuid"`
	DepartmentID string `query:"department_id" validate:"omitempty,uuid"`
	YearNumber   int    `query:"year_number"   validate:"omitempty,min=1,max=20"`
	Cursor       string `query:"cursor"        validate:"omitempty"`
	Limit        int    `query:"limit"         validate:"required,min=1,max=100"`
	Direction    string `query:"direction"     validate:"omitempty,oneof=next prev"`
}

// venue assignment
type AssignVenueRequest struct {
	VenueID  string `json:"venue_id"  validate:"required,uuid"`
	PeriodID string `json:"period_id" validate:"required,uuid"`
}

type RemoveVenueRequest struct {
	VenueID  string `json:"venue_id"  validate:"required,uuid"`
	PeriodID string `json:"period_id" validate:"required,uuid"`
}

type GetClassSectionVenuesRequest struct {
	PeriodID string `query:"period_id" validate:"omitempty,uuid"`
}
