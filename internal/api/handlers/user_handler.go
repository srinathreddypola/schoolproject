package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/userdomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService  *service.UserService
	rolesService *service.RolesService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (handler *UserHandler) CreateUser(c *gin.Context) {
	ins_id, exists := c.Get("institution_id")
	if !exists {
		response.Unauthorized(c, "unauthorized,institution id is provided")
	}
	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}
	var req request.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// parse class section id if provided
	var classSectionID *uuid.UUID
	if req.ClassSectionID != "" {
		id, err := uuid.Parse(req.ClassSectionID)
		if err != nil {
			response.BadRequest(c, response.ErrCodeBadRequest, "invalid class section id")
			return
		}
		classSectionID = &id
	}
	params := &service.CreateUserParams{
		InstitutionID:  ins_id.(uuid.UUID),
		BranchID:       branchID.(uuid.UUID),
		Email:          req.Email,
		PhoneNumber:    req.PhoneNumber,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		ProfilePicURL:  req.ProfilePicURL,
		Metadata:       userdomain.UserMetadata(req.Metadata),
		ClassSectionID: classSectionID, // nil if not provided
	}
	user, err := handler.userService.CreateUser(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "user created successfully", user)

}

func (handler *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}
	user, err := handler.userService.GetUserById(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "user fetched successfully", user)
}

func (handler *UserHandler) GetUsers(c *gin.Context) {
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
	var req request.GetUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	var status *userdomain.UserStatus
	if req.Status != "" {
		s := userdomain.UserStatus(req.Status)
		status = &s
	}
	var isEmailVerified *bool
	if req.IsEmailVerified != "" {
		val := req.IsEmailVerified == "true"
		isEmailVerified = &val
	}
	var isPhoneVerified *bool
	if req.IsPhoneVerified != "" {
		val := req.IsPhoneVerified == "true"
		isPhoneVerified = &val
	}
	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}
	params := &service.GetUsersParams{
		InstitutionID:   institutionID.(uuid.UUID),
		BranchID:        branchID.(uuid.UUID),
		Status:          status,
		IsEmailVerified: isEmailVerified,
		IsPhoneVerified: isPhoneVerified,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	users, cursorMeta, err := handler.userService.GetUsers(c.Request.Context(), params)

	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "users fetched successfully", users, cursorMeta)
}

func (handler *UserHandler) UpdateUserRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}
	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	params := &service.UpdateUserParams{
		ID:            id,
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		PhoneNumber:   req.PhoneNumber,
		ProfilePicURL: req.ProfilePicURL,
		Metadata:      userdomain.UserMetadata(req.Metadata),
	}
	user, err := handler.userService.UpdateUser(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "user updated successfully", user)
}

func (handler *UserHandler) UpdateUserStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}

	var req request.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	params := &service.UpdateUserStatusParams{
		ID:     id,
		Status: userdomain.UserStatus(req.Status),
	}
	if err := handler.userService.UpdateUserStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "user status updated successfully", nil)
}

func (handler *UserHandler) DeleteUserById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}

	params := &service.UpdateUserStatusParams{
		ID:     id,
		Status: userdomain.UserStatusDeleted,
	}

	if err := handler.userService.UpdateUserStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "user deleted successfully", nil)
}

func (handler *UserHandler) HardDeleteUserById(c *gin.Context) {
	//next release
	response.OK(c, "next release soon...!", nil)
}

// -------- User Role Operations --------

func (handler *UserHandler) AssignRole(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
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
	adminID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "user context missing")
		return
	}
	var req request.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid role id")
		return
	}
	params := &service.AssignRoleParams{
		UserID:        userID,
		RoleID:        roleID,
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		AssignedBy:    adminID.(uuid.UUID),
	}

	if err := handler.userService.AssignRole(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}
	response.OK(c, "role assigned successfully", nil)
}

func (handler *UserHandler) RevokeRole(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}

	adminID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "user context missing")
		return
	}
	var req request.RevokeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid role id")
		return
	}
	params := &service.RevokeRoleParams{
		UserID:    userID,
		RoleID:    roleID,
		RevokedBy: adminID.(uuid.UUID),
	}

	if err := handler.userService.RevokeRole(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "role revoked successfully", nil)
}

func (handler *UserHandler) GetUserRoles(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid user id")
		return
	}

	branchID, exists := c.Get("branch_id")
	if !exists {
		response.Unauthorized(c, "branch context missing")
		return
	}
	var req request.GetUserRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var activeOnly *bool
	if req.ActiveOnly != "" {
		val := req.ActiveOnly == "true"
		activeOnly = &val
	}
	params := &service.GetUserRolesParams{
		UserID:     userID,
		BranchID:   branchID.(uuid.UUID),
		ActiveOnly: activeOnly,
	}

	roles, err := handler.userService.GetUserRoles(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "user roles fetched successfully", roles)
}
