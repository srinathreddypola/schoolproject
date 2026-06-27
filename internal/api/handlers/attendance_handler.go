package handlers

import (
	"time"

	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/attendancedomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AttendanceHandler struct {
	attendanceService *service.AttendanceService
}

func NewAttendanceHandler(attendanceService *service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{attendanceService: attendanceService}
}

// -------- Session Operations --------

func (handler *AttendanceHandler) CreateSession(c *gin.Context) {
	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	var req request.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	timetableID, err := uuid.Parse(req.TimetableID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
		return
	}

	classSectionID, err := uuid.Parse(req.ClassSectionID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
		return
	}

	periodID, err := uuid.Parse(req.PeriodID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid date format, expected YYYY-MM-DD")
		return
	}

	params := &service.CreateSessionParams{
		InstitutionID:  institutionID.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
		TimetableID:    timetableID,
		ClassSectionID: classSectionID,
		SubjectID:      subjectID,
		PeriodID:       periodID,
		Date:           date,
	}

	session, err := handler.attendanceService.CreateSession(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "attendance session created successfully", session)
}

func (handler *AttendanceHandler) GetSession(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
		return
	}

	session, err := handler.attendanceService.GetSessionByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance session fetched successfully", session)
}

func (handler *AttendanceHandler) GetSessions(c *gin.Context) {
	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	var req request.GetSessionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var timetableID *uuid.UUID
	if req.TimetableID != "" {
		id, err := uuid.Parse(req.TimetableID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
			return
		}
		timetableID = &id
	}

	var classSectionID *uuid.UUID
	if req.ClassSectionID != "" {
		id, err := uuid.Parse(req.ClassSectionID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
			return
		}
		classSectionID = &id
	}

	var subjectID *uuid.UUID
	if req.SubjectID != "" {
		id, err := uuid.Parse(req.SubjectID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
			return
		}
		subjectID = &id
	}

	var periodID *uuid.UUID
	if req.PeriodID != "" {
		id, err := uuid.Parse(req.PeriodID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
			return
		}
		periodID = &id
	}

	var date *time.Time
	if req.Date != "" {
		d, err := time.Parse("2006-01-02", req.Date)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid date format, expected YYYY-MM-DD")
			return
		}
		date = &d
	}

	var marked *bool
	if req.Marked != "" {
		val := req.Marked == "true"
		marked = &val
	}

	var status *attendancedomain.SessionStatus
	if req.Status != "" {
		s := attendancedomain.SessionStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetSessionsParams{
		InstitutionID:  institutionID.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
		TimetableID:    timetableID,
		ClassSectionID: classSectionID,
		SubjectID:      subjectID,
		PeriodID:       periodID,
		Date:           date,
		Marked:         marked,
		Status:         status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	sessions, cursorMeta, err := handler.attendanceService.GetSessions(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "attendance sessions fetched successfully", sessions, cursorMeta)
}

func (handler *AttendanceHandler) UpdateSessionStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
		return
	}

	var req request.UpdateSessionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateSessionStatusParams{
		ID:     id,
		Status: attendancedomain.SessionStatus(req.Status),
	}

	if err := handler.attendanceService.UpdateSessionStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance session status updated successfully", nil)
}

func (handler *AttendanceHandler) DeleteSession(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
		return
	}

	params := &service.UpdateSessionStatusParams{
		ID:     id,
		Status: attendancedomain.SessionStatusDeleted,
	}

	if err := handler.attendanceService.UpdateSessionStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance session deleted successfully", nil)
}

// -------- Attendance Record Operations --------

func (handler *AttendanceHandler) MarkAttendance(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
		return
	}

	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	facultyUserID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "user context missing")
		return
	}

	var req request.CreateAttendanceRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	studentUserID, err := uuid.Parse(req.StudentUserID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid student user id")
		return
	}

	var remarks *string
	if req.Remarks != "" {
		remarks = &req.Remarks
	}

	params := &service.CreateAttendanceRecordParams{
		InstitutionID:    institutionID.(uuid.UUID),
		BranchID:         branchID.(uuid.UUID),
		SessionID:        sessionID,
		StudentUserID:    studentUserID,
		AttendanceStatus: attendancedomain.AttendanceStatus(req.AttendanceStatus),
		Remarks:          remarks,
		MarkedBy:         facultyUserID.(uuid.UUID),
	}

	record, err := handler.attendanceService.MarkAttendance(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "attendance marked successfully", record)
}

func (handler *AttendanceHandler) BulkMarkAttendance(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
		return
	}

	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	facultyUserID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "user context missing")
		return
	}

	var req request.BulkCreateAttendanceRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	entries := make([]service.AttendanceRecordEntry, 0, len(req.Records))
	for _, r := range req.Records {
		studentUserID, err := uuid.Parse(r.StudentUserID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid student user id: "+r.StudentUserID)
			return
		}

		var remarks *string
		if r.Remarks != "" {
			remarks = &r.Remarks
		}

		entries = append(entries, service.AttendanceRecordEntry{
			StudentUserID:    studentUserID,
			AttendanceStatus: attendancedomain.AttendanceStatus(r.AttendanceStatus),
			Remarks:          remarks,
		})
	}

	params := &service.BulkCreateAttendanceRecordParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		SessionID:     sessionID,
		MarkedBy:      facultyUserID.(uuid.UUID),
		Records:       entries,
	}

	if err := handler.attendanceService.BulkMarkAttendance(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance marked successfully for all students", nil)
}

func (handler *AttendanceHandler) UpdateAttendanceRecord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid record id")
		return
	}

	var req request.UpdateAttendanceRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var remarks *string
	if req.Remarks != "" {
		remarks = &req.Remarks
	}

	params := &service.UpdateAttendanceRecordParams{
		ID:               id,
		AttendanceStatus: attendancedomain.AttendanceStatus(req.AttendanceStatus),
		Remarks:          remarks,
	}

	record, err := handler.attendanceService.UpdateAttendanceRecord(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance record updated successfully", record)
}

func (handler *AttendanceHandler) GetAttendanceRecords(c *gin.Context) {
	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	var req request.GetAttendanceRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var sessionID *uuid.UUID
	if req.SessionID != "" {
		id, err := uuid.Parse(req.SessionID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid session id")
			return
		}
		sessionID = &id
	}

	var studentUserID *uuid.UUID
	if req.StudentUserID != "" {
		id, err := uuid.Parse(req.StudentUserID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid student user id")
			return
		}
		studentUserID = &id
	}

	var markedBy *uuid.UUID
	if req.MarkedBy != "" {
		id, err := uuid.Parse(req.MarkedBy)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid marked by user id")
			return
		}
		markedBy = &id
	}

	var attendanceStatus *attendancedomain.AttendanceStatus
	if req.AttendanceStatus != "" {
		s := attendancedomain.AttendanceStatus(req.AttendanceStatus)
		attendanceStatus = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetAttendanceRecordsParams{
		InstitutionID:    institutionID.(uuid.UUID),
		BranchID:         branchID.(uuid.UUID),
		SessionID:        sessionID,
		StudentUserID:    studentUserID,
		AttendanceStatus: attendanceStatus,
		MarkedBy:         markedBy,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	records, cursorMeta, err := handler.attendanceService.GetAttendanceRecords(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "attendance records fetched successfully", records, cursorMeta)
}

func (handler *AttendanceHandler) GetAttendanceRecord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid record id")
		return
	}

	record, err := handler.attendanceService.GetAttendanceRecordByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "attendance record fetched successfully", record)
}
