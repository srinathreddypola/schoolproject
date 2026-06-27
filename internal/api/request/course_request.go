package request

type CreateCourseRequest struct {
	DepartmentID  string `json:"department_id"   validate:"required,uuid"`
	Name          string `json:"name"            validate:"required,min=2,max=100"`
	DurationYears int    `json:"duration_years"  validate:"required,min=1,max=10"`
}

type UpdateCourseRequest struct {
	DepartmentID  string `json:"department_id"   validate:"required,uuid"`
	Name          string `json:"name"            validate:"required,min=2,max=100"`
	DurationYears int    `json:"duration_years"  validate:"required,min=1,max=10"`
}

type UpdateCourseStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending suspended deleted"`
}

type GetCoursesRequest struct {
	DepartmentID string `query:"department_id" validate:"omitempty,uuid"`
	Status       string `query:"status"        validate:"omitempty,oneof=active pending suspended deleted"`
	Cursor       string `query:"cursor"        validate:"omitempty"`
	Limit        int    `query:"limit"         validate:"required,min=1,max=100"`
	Direction    string `query:"direction"     validate:"omitempty,oneof=next prev"`
}
