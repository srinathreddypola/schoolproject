package request

type GetUserByIdRequest struct {
}

type UpdateUserRoleRequest struct {
}

type DeleteUserByIdRequest struct {
}

type HardeleteUserByIdRequest struct {
}

type CreateUserRequest struct {
	Email          string                 `json:"email"           validate:"required,email"`
	PhoneNumber    string                 `json:"phone_number"    validate:"required,min=10,max=15"`
	FirstName      string                 `json:"first_name"      validate:"required,min=2,max=50"`
	LastName       string                 `json:"last_name"       validate:"required,min=2,max=50"`
	ProfilePicURL  string                 `json:"profile_pic_url" validate:"omitempty,url"`
	Metadata       map[string]interface{} `json:"metadata"        validate:"omitempty"`
	ClassSectionID string                 `json:"class_section_id" validate:"omitempty,uuid"`
}

type UpdateUserRequest struct {
	FirstName     string                 `json:"first_name"      validate:"required,min=2,max=50"`
	LastName      string                 `json:"last_name"       validate:"required,min=2,max=50"`
	PhoneNumber   string                 `json:"phone_number"    validate:"required,min=10,max=15"`
	ProfilePicURL string                 `json:"profile_pic_url" validate:"omitempty,url"`
	Metadata      map[string]interface{} `json:"metadata"        validate:"omitempty"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending active suspended deleted"`
}

type GetUsersRequest struct {
	Status          string `query:"status"           validate:"omitempty,oneof=pending active suspended deleted"`
	IsEmailVerified string `query:"is_email_verified" validate:"omitempty,oneof=true false"`
	IsPhoneVerified string `query:"is_phone_verified" validate:"omitempty,oneof=true false"`
	Cursor          string `query:"cursor"           validate:"omitempty"`
	Limit           int    `query:"limit"            validate:"required,min=1,max=100"`
	Direction       string `query:"direction"        validate:"omitempty,oneof=next prev"`
}

//roles

type AssignRoleRequest struct {
	RoleID string `json:"role_id" validate:"required,uuid"`
}

type RevokeRoleRequest struct {
	RoleID string `json:"role_id" validate:"required,uuid"`
}

type GetUserRolesRequest struct {
	ActiveOnly string `query:"active_only" validate:"omitempty,oneof=true false"`
}
