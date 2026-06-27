package request

type GetVenueByIdRequest struct {
}

type UpdateVenueTypeRequest struct {
}

type DeleteVenueRequest struct {
}

type CreateVenueRequest struct {
	RoomNumber   string `json:"room_number"   validate:"required"`
	RoomType     string `json:"room_type"     validate:"required,oneof=classroom lab hall"`
	BuildingName string `json:"building_name" validate:"required"`
	Floor        int    `json:"floor"         validate:"required,min=0"`
	Capacity     int    `json:"capacity"      validate:"required,min=1"`
}

type UpdateVenueRequest struct {
	RoomNumber   string `json:"room_number"   validate:"required"`
	RoomType     string `json:"room_type"     validate:"required,oneof=classroom lab hall"`
	BuildingName string `json:"building_name" validate:"required"`
	Floor        int    `json:"floor"         validate:"required,min=0"`
	Capacity     int    `json:"capacity"      validate:"required,min=1"`
}

type UpdateVenueStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending idle deleted"`
}

type GetVenuesRequest struct {
	RoomType     string `query:"room_type"     validate:"omitempty,oneof=classroom lab hall"`
	Status       string `query:"status"        validate:"omitempty,oneof=active pending idle deleted"`
	BuildingName string `query:"building_name" validate:"omitempty"`
	Cursor       string `query:"cursor"        validate:"omitempty"`
	Limit        int    `query:"limit"         validate:"required,min=1,max=100"`
	Direction    string `query:"direction"     validate:"omitempty,oneof=next prev"`
}
