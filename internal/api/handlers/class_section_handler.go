package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ClassSectionHandler struct {
	classSectionService *service.ClassSectionService
}

func NewClassSectionHandler(classSectionService *service.ClassSectionService) *ClassSectionHandler {
	return &ClassSectionHandler{classSectionService: classSectionService}
}

func (handler *ClassSectionHandler) CreateClassSection(c *gin.Context) {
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

	var req request.CreateClassSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	courseID, err := uuid.Parse(req.CourseID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	params := &service.CreateClassSectionParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		CourseID:      courseID,
		DepartmentID:  departmentID,
		YearNumber:    req.YearNumber,
		Capacity:      req.Capacity,
	}

	classSection, err := handler.classSectionService.CreateClassSection(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "class section created successfully", classSection)
}

func (handler *ClassSectionHandler) GetClassSection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	classSection, err := handler.classSectionService.GetClassSectionByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "class section fetched successfully", classSection)
}

func (handler *ClassSectionHandler) GetClassSections(c *gin.Context) {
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

	var req request.GetClassSectionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var courseID *uuid.UUID
	if req.CourseID != "" {
		id, err := uuid.Parse(req.CourseID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
			return
		}
		courseID = &id
	}

	var departmentID *uuid.UUID
	if req.DepartmentID != "" {
		id, err := uuid.Parse(req.DepartmentID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
			return
		}
		departmentID = &id
	}

	var yearNumber *int
	if req.YearNumber != 0 {
		yearNumber = &req.YearNumber
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetClassSectionsParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		CourseID:      courseID,
		DepartmentID:  departmentID,
		YearNumber:    yearNumber,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	classSections, cursorMeta, err := handler.classSectionService.GetClassSections(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "class sections fetched successfully", classSections, cursorMeta)
}

func (handler *ClassSectionHandler) UpdateClassSection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	var req request.UpdateClassSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	courseID, err := uuid.Parse(req.CourseID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	params := &service.UpdateClassSectionParams{
		ID:           id,
		CourseID:     courseID,
		DepartmentID: departmentID,
		YearNumber:   req.YearNumber,
		Capacity:     req.Capacity,
	}

	classSection, err := handler.classSectionService.UpdateClassSection(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "class section updated successfully", classSection)
}

func (handler *ClassSectionHandler) DeleteClassSection(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	if err := handler.classSectionService.DeleteClassSection(c.Request.Context(), id); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "class section deleted successfully", nil)
}

// -------- Venue Assignment Operations --------

func (handler *ClassSectionHandler) AssignVenue(c *gin.Context) {
	idStr := c.Param("id")
	classSectionID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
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

	var req request.AssignVenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	venueID, err := uuid.Parse(req.VenueID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	periodID, err := uuid.Parse(req.PeriodID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	params := &service.AssignVenueParams{
		ClassSectionID: classSectionID,
		VenueID:        venueID,
		PeriodID:       periodID,
		InstitutionID:  institutionID.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
	}

	if err := handler.classSectionService.AssignVenue(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue assigned successfully", nil)
}

func (handler *ClassSectionHandler) RemoveVenue(c *gin.Context) {
	idStr := c.Param("id")
	classSectionID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	var req request.RemoveVenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	venueID, err := uuid.Parse(req.VenueID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	periodID, err := uuid.Parse(req.PeriodID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	params := &service.RemoveVenueParams{
		ClassSectionID: classSectionID,
		VenueID:        venueID,
		PeriodID:       periodID,
	}

	if err := handler.classSectionService.RemoveVenue(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue removed successfully", nil)
}

func (handler *ClassSectionHandler) GetClassSectionVenues(c *gin.Context) {
	idStr := c.Param("id")
	classSectionID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}

	var req request.GetClassSectionVenuesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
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

	params := &service.GetClassSectionVenuesParams{
		ClassSectionID: classSectionID,
		BranchID:       branchID.(uuid.UUID),
		PeriodID:       periodID,
	}

	venues, err := handler.classSectionService.GetClassSectionVenues(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "class section venues fetched successfully", venues)
}
