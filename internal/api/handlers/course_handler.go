package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/coursedomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CourseHandler struct {
	courseService *service.CourseService
}

func NewCourseHandler(courseService *service.CourseService) *CourseHandler {
	return &CourseHandler{courseService: courseService}
}

func (handler *CourseHandler) CreateCourse(c *gin.Context) {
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

	var req request.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	params := &service.CreateCourseParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		DepartmentID:  departmentID,
		Name:          req.Name,
		DurationYears: req.DurationYears,
	}

	course, err := handler.courseService.CreateCourse(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "course created successfully", course)
}

func (handler *CourseHandler) GetCourse(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	course, err := handler.courseService.GetCourseByID(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "course fetched successfully", course)
}

func (handler *CourseHandler) GetCourses(c *gin.Context) {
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

	var req request.GetCoursesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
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

	var status *coursedomain.CourseStatus
	if req.Status != "" {
		s := coursedomain.CourseStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetCoursesParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		DepartmentID:  departmentID,
		Status:        status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	courses, cursorMeta, err := handler.courseService.GetCourses(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "courses fetched successfully", courses, cursorMeta)
}

func (handler *CourseHandler) UpdateCourse(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	var req request.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid department id")
		return
	}

	params := &service.UpdateCourseParams{
		ID:            id,
		DepartmentID:  departmentID,
		Name:          req.Name,
		DurationYears: req.DurationYears,
	}

	course, err := handler.courseService.UpdateCourse(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "course updated successfully", course)
}

func (handler *CourseHandler) UpdateCourseStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	var req request.UpdateCourseStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateCourseStatusParams{
		ID:     id,
		Status: coursedomain.CourseStatus(req.Status),
	}

	if err := handler.courseService.UpdateCourseStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "course status updated successfully", nil)
}

func (handler *CourseHandler) DeleteCourse(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid course id")
		return
	}

	params := &service.UpdateCourseStatusParams{
		ID:     id,
		Status: coursedomain.CourseStatusDeleted,
	}

	if err := handler.courseService.UpdateCourseStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "course deleted successfully", nil)
}
