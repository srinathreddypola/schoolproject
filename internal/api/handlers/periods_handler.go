package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/perioddomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"

	"github.com/google/uuid"
)

type PeriodHandler struct {
	periodService *service.PeriodService
}

func NewPeriodHandler(periodService *service.PeriodService) *PeriodHandler {
	return &PeriodHandler{periodService: periodService}
}

func (handler *PeriodHandler) CreatePeriod(c *gin.Context) {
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

	var req request.CreatePeriodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// validate break type logic
	if req.IsBreak && req.BreakType == "" {
		response.BadRequest(c, response.ErrCodeBadRequest, "break type is required when is_break is true")
		return
	}

	if !req.IsBreak && req.BreakType != "" {
		response.BadRequest(c, response.ErrCodeBadRequest, "break type must be empty when is_break is false")
		return
	}

	var breakType *perioddomain.BreakType
	if req.BreakType != "" {
		bt := perioddomain.BreakType(req.BreakType)
		breakType = &bt
	}

	params := &service.CreatePeriodParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		IsBreak:       req.IsBreak,
		BreakType:     breakType,
	}

	period, err := handler.periodService.CreatePeriod(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "period created successfully", period)
}

func (handler *PeriodHandler) GetPeriod(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	period, err := handler.periodService.GetPeriodById(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "period fetched successfully", period)
}

func (handler *PeriodHandler) GetPeriods(c *gin.Context) {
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

	var req request.GetPeriodsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var isBreak *bool
	if req.IsBreak != "" {
		val := req.IsBreak == "true"
		isBreak = &val
	}

	var breakType *perioddomain.BreakType
	if req.BreakType != "" {
		bt := perioddomain.BreakType(req.BreakType)
		breakType = &bt
	}

	var status *perioddomain.PeriodStatus
	if req.Status != "" {
		s := perioddomain.PeriodStatus(req.Status)
		status = &s
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetPeriodsParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		IsBreak:       isBreak,
		BreakType:     breakType,
		Status:        status,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	periods, cursorMeta, err := handler.periodService.GetPeriods(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "periods fetched successfully", periods, cursorMeta)
}

func (handler *PeriodHandler) UpdatePeriod(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	var req request.UpdatePeriodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	if req.IsBreak && req.BreakType == "" {
		response.BadRequest(c, response.ErrCodeBadRequest, "break type is required when is_break is true")
		return
	}

	if !req.IsBreak && req.BreakType != "" {
		response.BadRequest(c, response.ErrCodeBadRequest, "break type must be empty when is_break is false")
		return
	}

	var breakType *perioddomain.BreakType
	if req.BreakType != "" {
		bt := perioddomain.BreakType(req.BreakType)
		breakType = &bt
	}

	params := &service.UpdatePeriodParams{
		ID:        id,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		IsBreak:   req.IsBreak,
		BreakType: breakType,
	}

	period, err := handler.periodService.UpdatePeriod(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "period updated successfully", period)
}

func (handler *PeriodHandler) UpdatePeriodStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	var req request.UpdatePeriodStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdatePeriodStatusParams{
		ID:     id,
		Status: perioddomain.PeriodStatus(req.Status),
	}

	if err := handler.periodService.UpdatePeriodStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "period status updated successfully", nil)
}

func (handler *PeriodHandler) DeletePeriod(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid period id")
		return
	}

	params := &service.UpdatePeriodStatusParams{
		ID:     id,
		Status: perioddomain.PeriodStatusDeleted,
	}

	if err := handler.periodService.UpdatePeriodStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "period deleted successfully", nil)
}
