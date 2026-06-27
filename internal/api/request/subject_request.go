package request

type CreateSubjectRequest struct {
	CourseID     string `json:"course_id"     validate:"required,uuid"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
	Code         string `json:"code"          validate:"required,min=2,max=20"`
	Name         string `json:"name"          validate:"required,min=2,max=100"`
	Credits      int    `json:"credits"       validate:"required,min=1,max=20"`
	IsLab        bool   `json:"is_lab"`
}

type UpdateSubjectRequest struct {
	CourseID     string `json:"course_id"     validate:"required,uuid"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
	Code         string `json:"code"          validate:"required,min=2,max=20"`
	Name         string `json:"name"          validate:"required,min=2,max=100"`
	Credits      int    `json:"credits"       validate:"required,min=1,max=20"`
	IsLab        bool   `json:"is_lab"`
}

type UpdateSubjectStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending suspended deleted"`
}

type GetSubjectsRequest struct {
	CourseID     string `query:"course_id"     validate:"omitempty,uuid"`
	DepartmentID string `query:"department_id" validate:"omitempty,uuid"`
	IsLab        string `query:"is_lab"        validate:"omitempty,oneof=true false"`
	Status       string `query:"status"        validate:"omitempty,oneof=active pending suspended deleted"`
	Cursor       string `query:"cursor"        validate:"omitempty"`
	Limit        int    `query:"limit"         validate:"required,min=1,max=100"`
	Direction    string `query:"direction"     validate:"omitempty,oneof=next prev"`
}
