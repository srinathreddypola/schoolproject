package request

type CreateDepartmentRequest struct {
	Name      string `json:"name"       validate:"required,min=2,max=100"`
	Code      string `json:"code"       validate:"required,min=2,max=20"`
	HODUserID string `json:"hod_user_id" validate:"omitempty,uuid"`
}

type UpdateDepartmentRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Code string `json:"code" validate:"required,min=2,max=20"`
}

type UpdateDepartmentStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending suspended deleted"`
}

type AssignHODRequest struct {
	HODUserID string `json:"hod_user_id" validate:"required,uuid"`
}

type GetDepartmentsRequest struct {
	Status    string `query:"status"    validate:"omitempty,oneof=active pending suspended deleted"`
	Cursor    string `query:"cursor"    validate:"omitempty"`
	Limit     int    `query:"limit"     validate:"required,min=1,max=100"`
	Direction string `query:"direction" validate:"omitempty,oneof=next prev"`
}
