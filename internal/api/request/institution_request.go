package request

type CreateInstitutionRequest struct {
	Code    string   `json:"code"          validate:"required,min=3,max=20"`
	Name    string   `json:"name"          validate:"required,min=3,max=100"`
	Type    []string `json:"type"          validate:"required,oneof=school college university"`
	Email   string   `json:"email"         validate:"required,email"`
	Phone   string   `json:"phone"         validate:"required,min=10,max=15"`
	Address AddressRequest
	LogoURL string `json:"logo_url"      validate:"omitempty,url"`
}

type AddressRequest struct {
	AddressLane1 string `json:"address_lane1" validate:"required"`
	AddressLane2 string `json:"address_lane2"`
	City         string `json:"city"          validate:"required"`
	State        string `json:"state"         validate:"required"`
	Pincode      string `json:"pincode"       validate:"required,min=6,max=10"`
	Country      string `json:"country"       validate:"required"`
}

type UpdateInstitutionRequest struct {
	Name    string   `json:"name"          validate:"required,min=3,max=100"`
	Type    []string `json:"type"          validate:"required,oneof=school college university"`
	Email   string   `json:"email"         validate:"required,email"`
	Phone   string   `json:"phone"         validate:"required,min=10,max=15"`
	Address AddressRequest
	LogoURL string `json:"logo_url"      validate:"omitempty,url"`
}

type RetrieveInstitutionByIdRequest struct {
}

type GetInstitutionsRequest struct {
	Status    string `query:"status"    validate:"omitempty,oneof=pending active suspended deleted"`
	Type      string `query:"type"      validate:"omitempty,oneof=school college university"`
	City      string `query:"city"      validate:"omitempty"`
	Cursor    string `query:"cursor"    validate:"omitempty"`
	Limit     int    `query:"limit"     validate:"required,min=1,max=100"`
	Direction string `query:"direction" validate:"omitempty,oneof=next prev"`
}

type UpdateStatusInstitutionRequest struct {
	Status string `json:"status" validate:"required,oneof=pending active suspended deleted"`
}

type UpgradePlanInstitutionRequest struct {
	Plan string `json:"plan" validate:"required,oneof=free plus pro promax"`
}

type DeleteInstitutionRequest struct {
}
