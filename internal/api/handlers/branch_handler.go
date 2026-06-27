package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/branchdomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BranchHandler struct {
	branchService *service.BranchService
}

func NewBranchHandler(br_service *service.BranchService) *BranchHandler {
	return &BranchHandler{branchService: br_service}
}

func (handler *BranchHandler) CreateBranch(c *gin.Context) {
	//institution_id from jwt context(middleware inject this)
	ins_id, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "unauthorized insitution context is missing")
		return
	}
	var req request.CreateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	params := &service.CreateBranchParams{
		InstitutionID: ins_id.(uuid.UUID),
		Code:          req.Code,
		Name:          req.Name,
		Email:         req.Email,
		Phone:         req.Phone,
		Address: domain.Address{
			Lane1:   req.Address.AddressLane1,
			Lane2:   req.Address.AddressLane2,
			City:    req.Address.City,
			State:   req.Address.State,
			Pincode: req.Address.Pincode,
			Country: req.Address.Country,
		},
		LogoURL: req.LogoURL,
	}

	branch, err := handler.branchService.CreateBranch(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}
	response.Created(c, "branch created successfully", branch)
}

func (handler *BranchHandler) GetBranchById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid branch id")
		return
	}
	branch, err := handler.branchService.GetBranchById(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "branch fetched successfully", branch)
}

func (handler *BranchHandler) GetBranches(c *gin.Context) {
	institutionID, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "institution context missing")
		return
	}
	var req request.GetBranchesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	var status *branchdomain.BranchStatus
	if req.Status != "" {
		s := branchdomain.BranchStatus(req.Status)
		status = &s
	}
	var city *string
	if req.City != "" {
		city = &req.City
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := service.GetBranchesParams{
		InstitutionID: institutionID.(uuid.UUID),
		Status:        status,
		City:          city,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}
	branches, cursorMeta, err := handler.branchService.GetBranches(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "branches fetched successfully", branches, cursorMeta)

}

func (handler *BranchHandler) UpdateBranch(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid branch id")
		return
	}

	var req request.UpdateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateBranchParams{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
		Address: domain.Address{
			Lane1:   req.Address.AddressLane1,
			Lane2:   req.Address.AddressLane2,
			City:    req.Address.City,
			State:   req.Address.State,
			Pincode: req.Address.Pincode,
			Country: req.Address.Country,
		},
		LogoURL: req.LogoURL,
	}

	branch, err := handler.branchService.UpdateBranch(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "branch updated successfully", branch)
}

func (handler *BranchHandler) UpdateBranchStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid branch id")
		return
	}

	var req request.UpdateBranchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateBranchStatusParams{
		ID:     id,
		Status: branchdomain.BranchStatus(req.Status),
	}

	if err := handler.branchService.UpdateBranchStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "branch status updated successfully", nil)
}

func (handler *BranchHandler) DeleteBranch(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid branch id")
		return
	}

	params := &service.UpdateBranchStatusParams{
		ID:     id,
		Status: branchdomain.StatusDeleted,
	}

	if err := handler.branchService.UpdateBranchStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "branch deleted successfully", nil)
}
