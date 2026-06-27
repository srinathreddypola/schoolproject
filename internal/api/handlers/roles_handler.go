package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/rolesdomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RolesHandler struct {
	rolesService *service.RolesService
}

func NewRolesHandler(rolesService *service.RolesService) *RolesHandler {
	return &RolesHandler{rolesService: rolesService}
}

func (h *RolesHandler) CreateRole(c *gin.Context) {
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

	var req request.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.CreateRoleParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchId:      branchID.(uuid.UUID),
		Name:          req.Name,
		Description:   req.Description,
		Metadata:      rolesdomain.RoleMetadata(req.Metadata),
	}

	role, err := h.rolesService.CreateRole(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "role created successfully", role)
}

func (h *RolesHandler) GetRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid role id")
		return
	}

	role, err := h.rolesService.GetRole(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "role fetched successfully", role)
}

func (h *RolesHandler) GetRoles(c *gin.Context) {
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

	var req request.GetRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var isSysRole *bool
	if req.IsSysRole != "" {
		val := req.IsSysRole == "true"
		isSysRole = &val
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetRolesParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		IsSysRole:     isSysRole,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	roles, cursorMeta, err := h.rolesService.GetRoles(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "roles fetched successfully", roles, cursorMeta)
}

func (h *RolesHandler) UpdateRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid role id")
		return
	}

	var req request.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateRoleParams{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Metadata:    rolesdomain.RoleMetadata(req.Metadata),
	}

	role, err := h.rolesService.UpdateRole(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "role updated successfully", role)
}

func (h *RolesHandler) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid role id")
		return
	}

	if err := h.rolesService.DeleteRole(c.Request.Context(), id); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "role deleted successfully", nil)
}
