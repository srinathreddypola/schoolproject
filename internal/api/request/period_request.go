package request

type CreatePeriodRequest struct {
	StartTime string `json:"start_time" validate:"required"`
	EndTime   string `json:"end_time"   validate:"required"`
	IsBreak   bool   `json:"is_break"`
	BreakType string `json:"break_type" validate:"omitempty,oneof=lunch recess short_break"`
}

type UpdatePeriodRequest struct {
	StartTime string `json:"start_time" validate:"required"`
	EndTime   string `json:"end_time"   validate:"required"`
	IsBreak   bool   `json:"is_break"`
	BreakType string `json:"break_type" validate:"omitempty,oneof=lunch recess short_break"`
}

type UpdatePeriodStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending suspended deleted"`
}

type GetPeriodsRequest struct {
	IsBreak   string `query:"is_break"   validate:"omitempty,oneof=true false"`
	BreakType string `query:"break_type" validate:"omitempty,oneof=lunch recess short_break"`
	Status    string `query:"status"     validate:"omitempty,oneof=active pending suspended deleted"`
	Cursor    string `query:"cursor"     validate:"omitempty"`
	Limit     int    `query:"limit"      validate:"required,min=1,max=100"`
	Direction string `query:"direction"  validate:"omitempty,oneof=next prev"`
}
