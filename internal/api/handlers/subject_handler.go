package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/subjectdomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SubjectHandler struct {
	subjectService *service.SubjectService
}

func NewSubjectHandler(subjectService *service.SubjectService) *SubjectHandler {
	return &SubjectHandler{subjectService: subjectService}
}

func (handler *SubjectHandler) CreateSubject(c *gin.Context) {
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

	var req request.CreateSubjectRequest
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

	params := &service.CreateSubjectParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		CourseID:      courseID,
		DepartmentID:  departmentID,
		Code:          req.Code,
		Name:          req.Name,
		Credits:       req.Credits,
		IsLab:         req.IsLab,
	}

	subject, err := handler.subjectService.CreateSubject(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "subject created successfully", subject)
}

func (handler *SubjectHandler) GetSubject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
		return
	}

	subject, err := handler.subjectService.GetSubjectByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "subject fetched successfully", subject)
}

func (handler *SubjectHandler) GetSubjects(c *gin.Context) {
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

	var req request.GetSubjectsRequest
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

	var isLab *bool
	if req.IsLab != "" {
		val := req.IsLab == "true"
		isLab = &val
	}

	var status *subjectdomain.SubjectStatus
	if req.Status != "" {
		s := subjectdomain.SubjectStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetSubjectsParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		CourseID:      courseID,
		DepartmentID:  departmentID,
		IsLab:         isLab,
		Status:        status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	subjects, cursorMeta, err := handler.subjectService.GetSubjects(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "subjects fetched successfully", subjects, cursorMeta)
}

func (handler *SubjectHandler) UpdateSubject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
		return
	}

	var req request.UpdateSubjectRequest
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

	params := &service.UpdateSubjectParams{
		ID:           id,
		CourseID:     courseID,
		DepartmentID: departmentID,
		Code:         req.Code,
		Name:         req.Name,
		Credits:      req.Credits,
		IsLab:        req.IsLab,
	}

	subject, err := handler.subjectService.UpdateSubject(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "subject updated successfully", subject)
}

func (handler *SubjectHandler) UpdateSubjectStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
		return
	}

	var req request.UpdateSubjectStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateSubjectStatusParams{
		ID:     id,
		Status: subjectdomain.SubjectStatus(req.Status),
	}

	if err := handler.subjectService.UpdateSubjectStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "subject status updated successfully", nil)
}

func (handler *SubjectHandler) DeleteSubject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid subject id")
		return
	}

	params := &service.UpdateSubjectStatusParams{
		ID:     id,
		Status: subjectdomain.SubjectStatusDeleted,
	}

	if err := handler.subjectService.UpdateSubjectStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "subject deleted successfully", nil)
}
