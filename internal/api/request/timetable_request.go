package request

type CreateTimetableRequest struct {
	ClassSectionID string `json:"class_section_id" validate:"required,uuid"`
	SubjectID      string `json:"subject_id"       validate:"required,uuid"`
	FacultyUserID  string `json:"faculty_user_id"  validate:"required,uuid"`
	VenueID        string `json:"venue_id"         validate:"required,uuid"`
	DayOfWeek      string `json:"day_of_week"      validate:"required,oneof=monday tuesday wednesday thursday friday saturday sunday"`
}

type UpdateTimetableRequest struct {
	ClassSectionID string `json:"class_section_id" validate:"required,uuid"`
	SubjectID      string `json:"subject_id"       validate:"required,uuid"`
	FacultyUserID  string `json:"faculty_user_id"  validate:"required,uuid"`
	VenueID        string `json:"venue_id"         validate:"required,uuid"`
	DayOfWeek      string `json:"day_of_week"      validate:"required,oneof=monday tuesday wednesday thursday friday saturday sunday"`
}

type UpdateTimetableStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending suspended deleted"`
}

type GetTimetablesRequest struct {
	ClassSectionID string `query:"class_section_id" validate:"omitempty,uuid"`
	SubjectID      string `query:"subject_id"       validate:"omitempty,uuid"`
	FacultyUserID  string `query:"faculty_user_id"  validate:"omitempty,uuid"`
	VenueID        string `query:"venue_id"         validate:"omitempty,uuid"`
	DayOfWeek      string `query:"day_of_week"      validate:"omitempty,oneof=monday tuesday wednesday thursday friday saturday sunday"`
	Status         string `query:"status"           validate:"omitempty,oneof=active pending suspended deleted"`
	Cursor         string `query:"cursor"           validate:"omitempty"`
	Limit          int    `query:"limit"            validate:"required,min=1,max=100"`
	Direction      string `query:"direction"        validate:"omitempty,oneof=next prev"`
}
