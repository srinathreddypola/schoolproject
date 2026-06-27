package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/venuedomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type VenueHandler struct {
	venueService *service.VenueService
}

func NewVenueHandler(venueService *service.VenueService) *VenueHandler {
	return &VenueHandler{venueService: venueService}
}

func (handler *VenueHandler) CreateVenue(c *gin.Context) {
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

	var req request.CreateVenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.CreateVenueParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		RoomNumber:    req.RoomNumber,
		RoomType:      venuedomain.RoomType(req.RoomType),
		BuildingName:  req.BuildingName,
		Floor:         req.Floor,
		Capacity:      req.Capacity,
	}

	venue, err := handler.venueService.CreateVenue(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "venue created successfully", venue)
}

func (handler *VenueHandler) GetVenue(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	venue, err := handler.venueService.GetVenueById(c.Request.Context(), id)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue fetched successfully", venue)
}

func (handler *VenueHandler) GetVenues(c *gin.Context) {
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

	var req request.GetVenuesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	var roomType *venuedomain.RoomType
	if req.RoomType != "" {
		rt := venuedomain.RoomType(req.RoomType)
		roomType = &rt
	}

	var status *venuedomain.VenueStatus
	if req.Status != "" {
		s := venuedomain.VenueStatus(req.Status)
		status = &s
	}

	var buildingName *string
	if req.BuildingName != "" {
		buildingName = &req.BuildingName
	}

	var cursor *string
	if req.Cursor != "" {
		cursor = &req.Cursor
	}

	params := &service.GetVenuesParams{
		InstitutionID: institutionID.(uuid.UUID),
		BranchID:      branchID.(uuid.UUID),
		RoomType:      roomType,
		Status:        status,
		BuildingName:  buildingName,
		Pagination: service.CursorPaginationParams{
			Cursor:    cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	venues, cursorMeta, err := handler.venueService.GetVenues(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.List(c, "venues fetched successfully", venues, cursorMeta)
}

func (handler *VenueHandler) UpdateVenue(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	var req request.UpdateVenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateVenueParams{
		ID:           id,
		RoomNumber:   req.RoomNumber,
		RoomType:     venuedomain.RoomType(req.RoomType),
		BuildingName: req.BuildingName,
		Floor:        req.Floor,
		Capacity:     req.Capacity,
	}

	venue, err := handler.venueService.UpdateVenue(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue updated successfully", venue)
}

func (handler *VenueHandler) UpdateVenueStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	var req request.UpdateVenueStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := &service.UpdateVenueStatusParams{
		ID:     id,
		Status: venuedomain.VenueStatus(req.Status),
	}

	if err := handler.venueService.UpdateVenueStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue status updated successfully", nil)
}

func (handler *VenueHandler) DeleteVenue(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid venue id")
		return
	}

	params := &service.UpdateVenueStatusParams{
		ID:     id,
		Status: venuedomain.VenueStatusDeleted,
	}

	if err := handler.venueService.UpdateVenueStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "venue deleted successfully", nil)
}
