package request

type CreateSessionRequest struct {
	TimetableID    string `json:"timetable_id"     validate:"required,uuid"`
	ClassSectionID string `json:"class_section_id" validate:"required,uuid"`
	SubjectID      string `json:"subject_id"       validate:"required,uuid"`
	PeriodID       string `json:"period_id"        validate:"required,uuid"`
	Date           string `json:"date"             validate:"required"`
}

type UpdateSessionStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active pending deleted"`
}

type GetSessionsRequest struct {
	TimetableID    string `query:"timetable_id"     validate:"omitempty,uuid"`
	ClassSectionID string `query:"class_section_id" validate:"omitempty,uuid"`
	SubjectID      string `query:"subject_id"       validate:"omitempty,uuid"`
	PeriodID       string `query:"period_id"        validate:"omitempty,uuid"`
	Date           string `query:"date"             validate:"omitempty"`
	Marked         string `query:"marked"           validate:"omitempty,oneof=true false"`
	Status         string `query:"status"           validate:"omitempty,oneof=active pending deleted"`
	Cursor         string `query:"cursor"           validate:"omitempty"`
	Limit          int    `query:"limit"            validate:"required,min=1,max=100"`
	Direction      string `query:"direction"        validate:"omitempty,oneof=next prev"`
}

// single record
type CreateAttendanceRecordRequest struct {
	StudentUserID    string `json:"student_user_id"    validate:"required,uuid"`
	AttendanceStatus string `json:"attendance_status"  validate:"required,oneof=present absent late on_duty"`
	Remarks          string `json:"remarks"            validate:"omitempty,max=30"`
}

// bulk marking — most common operation
type BulkCreateAttendanceRecordRequest struct {
	Records []AttendanceRecordEntryRequest `json:"records" validate:"required,min=1,dive"`
}

type AttendanceRecordEntryRequest struct {
	StudentUserID    string `json:"student_user_id"   validate:"required,uuid"`
	AttendanceStatus string `json:"attendance_status" validate:"required,oneof=present absent late on_duty"`
	Remarks          string `json:"remarks"           validate:"omitempty,max=30"`
}

type UpdateAttendanceRecordRequest struct {
	AttendanceStatus string `json:"attendance_status" validate:"required,oneof=present absent late on_duty"`
	Remarks          string `json:"remarks"           validate:"omitempty,max=30"`
}

type GetAttendanceRecordsRequest struct {
	SessionID        string `query:"session_id"        validate:"omitempty,uuid"`
	StudentUserID    string `query:"student_user_id"   validate:"omitempty,uuid"`
	AttendanceStatus string `query:"attendance_status" validate:"omitempty,oneof=present absent late on_duty"`
	MarkedBy         string `query:"marked_by"         validate:"omitempty,uuid"`
	Cursor           string `query:"cursor"            validate:"omitempty"`
	Limit            int    `query:"limit"             validate:"required,min=1,max=100"`
	Direction        string `query:"direction"         validate:"omitempty,oneof=next prev"`
}
