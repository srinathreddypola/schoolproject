package request

type CreateRoleRequest struct {
	Name        string                 `json:"name"        validate:"required,min=2,max=50"`
	Description string                 `json:"description" validate:"omitempty,max=255"`
	Metadata    map[string]interface{} `json:"metadata"    validate:"omitempty"`
}

type UpdateRoleRequest struct {
	Name        string                 `json:"name"        validate:"required,min=2,max=50"`
	Description string                 `json:"description" validate:"omitempty,max=255"`
	Metadata    map[string]interface{} `json:"metadata"    validate:"omitempty"`
}

type GetRolesRequest struct {
	IsSysRole string `query:"is_sys_role" validate:"omitempty,oneof=true false"`
	Cursor    string `query:"cursor"      validate:"omitempty"`
	Limit     int    `query:"limit"       validate:"required,min=1,max=100"`
	Direction string `query:"direction"   validate:"omitempty,oneof=next prev"`
}
