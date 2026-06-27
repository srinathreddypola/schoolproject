package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/departmentdomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DepartmentHandler struct {
	departmentService *service.DepartmentService
}

func NewDepartmentHandler(departmentService *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{departmentService: departmentService}
}

func (handler *DepartmentHandler) CreateDepartment(c *gin.Context) {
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

	var req request.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var hodUserID *uuid.UUID
	if req.HODUserID != "" {
		id, err := uuid.Parse(req.HODUserID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid hod user id")
			return
		}
		hodUserID = &id
	}

	params := &service.CreateDepartmentParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		Name:          req.Name,
		Code:          req.Code,
		HODUserID:     hodUserID,
	}

	department, err := handler.departmentService.CreateDepartment(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "department created successfully", department)
}

func (handler *DepartmentHandler) GetDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	department, err := handler.departmentService.GetDepartmentByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "department fetched successfully", department)
}

func (handler *DepartmentHandler) GetDepartments(c *gin.Context) {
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

	var req request.GetDepartmentsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var status *departmentdomain.DepartmentStatus
	if req.Status != "" {
		s := departmentdomain.DepartmentStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetDepartmentsParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		Status:        status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	departments, cursorMeta, err := handler.departmentService.GetDepartments(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "departments fetched successfully", departments, cursorMeta)
}

func (handler *DepartmentHandler) UpdateDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	var req request.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateDepartmentParams{
		ID:   id,
		Name: req.Name,
		Code: req.Code,
	}

	department, err := handler.departmentService.UpdateDepartment(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "department updated successfully", department)
}

func (handler *DepartmentHandler) UpdateDepartmentStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	var req request.UpdateDepartmentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateDepartmentStatusParams{
		ID:     id,
		Status: departmentdomain.DepartmentStatus(req.Status),
	}

	if err := handler.departmentService.UpdateDepartmentStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "department status updated successfully", nil)
}

func (handler *DepartmentHandler) AssignHOD(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	var req request.AssignHODRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	hodUserID, err := uuid.Parse(req.HODUserID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid hod user id")
		return
	}

	params := &service.AssignHODParams{
		ID:        id,
		HODUserID: hodUserID,
	}

	if err := handler.departmentService.AssignHOD(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "hod assigned successfully", nil)
}

func (handler *DepartmentHandler) DeleteDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	params := &service.UpdateDepartmentStatusParams{
		ID:     id,
		Status: departmentdomain.DepartmentStatusDeleted,
	}

	if err := handler.departmentService.UpdateDepartmentStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "department deleted successfully", nil)
}
