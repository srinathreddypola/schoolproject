package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/timetabledomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TimetableHandler struct {
	timetableService *service.TimetableService
}

func NewTimetableHandler(timetableService *service.TimetableService) *TimetableHandler {
	return &TimetableHandler{timetableService: timetableService}
}

func (handler *TimetableHandler) CreateTimetable(c *gin.Context) {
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

	var req request.CreateTimetableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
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

	facultyUserID, err := uuid.Parse(req.FacultyUserID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid faculty user id")
		return
	}

	venueID, err := uuid.Parse(req.VenueID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	params := &service.CreateTimetableParams{
		InstitutionID:  institutionID.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
		ClassSectionID: classSectionID,
		SubjectID:      subjectID,
		FacultyUserID:  facultyUserID,
		VenueID:        venueID,
		DayOfWeek:      timetabledomain.DayOfWeek(req.DayOfWeek),
	}

	timetable, err := handler.timetableService.CreateTimetable(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "timetable created successfully", timetable)
}

func (handler *TimetableHandler) GetTimetable(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
		return
	}

	timetable, err := handler.timetableService.GetTimetableByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "timetable fetched successfully", timetable)
}

func (handler *TimetableHandler) GetTimetables(c *gin.Context) {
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

	var req request.GetTimetablesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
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

	var facultyUserID *uuid.UUID
	if req.FacultyUserID != "" {
		id, err := uuid.Parse(req.FacultyUserID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid faculty user id")
			return
		}
		facultyUserID = &id
	}

	var venueID *uuid.UUID
	if req.VenueID != "" {
		id, err := uuid.Parse(req.VenueID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
			return
		}
		venueID = &id
	}

	var dayOfWeek *timetabledomain.DayOfWeek
	if req.DayOfWeek != "" {
		d := timetabledomain.DayOfWeek(req.DayOfWeek)
		dayOfWeek = &d
	}

	var status *timetabledomain.TimetableStatus
	if req.Status != "" {
		s := timetabledomain.TimetableStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetTimetablesParams{
		InstitutionID:  institutionID.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
		ClassSectionID: classSectionID,
		SubjectID:      subjectID,
		FacultyUserID:  facultyUserID,
		VenueID:        venueID,
		DayOfWeek:      dayOfWeek,
		Status:         status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	timetables, cursorMeta, err := handler.timetableService.GetTimetables(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "timetables fetched successfully", timetables, cursorMeta)
}

func (handler *TimetableHandler) UpdateTimetable(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
		return
	}

	var req request.UpdateTimetableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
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

	facultyUserID, err := uuid.Parse(req.FacultyUserID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid faculty user id")
		return
	}

	venueID, err := uuid.Parse(req.VenueID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	params := &service.UpdateTimetableParams{
		ID:             id,
		ClassSectionID: classSectionID,
		SubjectID:      subjectID,
		FacultyUserID:  facultyUserID,
		VenueID:        venueID,
		DayOfWeek:      timetabledomain.DayOfWeek(req.DayOfWeek),
	}

	timetable, err := handler.timetableService.UpdateTimetable(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "timetable updated successfully", timetable)
}

func (handler *TimetableHandler) UpdateTimetableStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
		return
	}

	var req request.UpdateTimetableStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateTimetableStatusParams{
		ID:     id,
		Status: timetabledomain.TimetableStatus(req.Status),
	}

	if err := handler.timetableService.UpdateTimetableStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "timetable status updated successfully", nil)
}

func (handler *TimetableHandler) DeleteTimetable(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid timetable id")
		return
	}

	params := &service.UpdateTimetableStatusParams{
		ID:     id,
		Status: timetabledomain.TimetableStatusDeleted,
	}

	if err := handler.timetableService.UpdateTimetableStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "timetable deleted successfully", nil)
}
