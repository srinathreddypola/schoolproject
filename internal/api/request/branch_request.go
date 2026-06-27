package request

type CreateBranchRequest struct {
	Code  string `json:"code"     validate:"required,min=3,max=20"`
	Name  string `json:"name"     validate:"required,min=3,max=100"`
	Email string `json:"email"    validate:"required,email"`
	Phone string `json:"phone"    validate:"required,min=10,max=15"`
	//
	Address AddressRequest
	LogoURL string `json:"logo_url" validate:"omitempty,url"`
}

type UpdateBranchRequest struct {
	Name    string         `json:"name"     validate:"required,min=3,max=100"`
	Email   string         `json:"email"    validate:"required,email"`
	Phone   string         `json:"phone"    validate:"required,min=10,max=15"`
	Address AddressRequest `json:"address"  validate:"required"`
	LogoURL string         `json:"logo_url" validate:"omitempty,url"`
}

type UpdateBranchStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active suspended deleted"`
}

type GetBranchesRequest struct {
	Status    string `query:"status"    validate:"omitempty,oneof=active suspended deleted"`
	City      string `query:"city"      validate:"omitempty"`
	Cursor    string `query:"cursor"    validate:"omitempty"`
	Limit     int    `query:"limit"     validate:"required,min=1,max=100"`
	Direction string `query:"direction" validate:"omitempty,oneof=next prev"`
}
