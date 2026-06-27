package handlers

import (
	"imsdemo/internal/api/request"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain"
	"imsdemo/internal/domain/institutiondomain"
	"imsdemo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InstitutionHandler struct {
	institutionService *service.InstitutionService
}

func NewInstitutionHandler(ins_service *service.InstitutionService) *InstitutionHandler {
	return &InstitutionHandler{institutionService: ins_service}
}

func (handler *InstitutionHandler) CreateInstitution(c *gin.Context) {
	var req request.CreateInstitutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	params := service.CreateInstitutionParams{
		Code:  req.Code,
		Name:  req.Name,
		Type:  institutiondomain.InstitutionType(req.Type[0]), //this must ne change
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
	inst, err := handler.institutionService.CreateInstitution(c.Request.Context(), params)

	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.Created(c, "Institution Created", inst)
}

func (handler *InstitutionHandler) GetInstitution(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid institution id")
		return
	}
	inst, err := handler.institutionService.GetInstitution(c.Request.Context(), id)

	if err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "fetched successfully", inst)

}

func (handler *InstitutionHandler) GetInstitutions(c *gin.Context) {
	var req request.GetInstitutionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	//build optional filters
	var status *institutiondomain.InstitutionStatus
	if req.Status != "" {
		s := institutiondomain.InstitutionStatus(req.Status)
		status = &s
	}

	var instType *institutiondomain.InstitutionType
	if req.Type != "" {
		t := institutiondomain.InstitutionType(req.Type)
		instType = &t
	}

	var city *string
	if req.City != "" {
		city = &req.City
	}

	params := service.GetInstitutionsParams{
		Status: status,
		Type:   instType,
		City:   city,
		Pagination: service.CursorPaginationParams{
			Cursor:    &req.Cursor,
			Limit:     req.Limit,
			Direction: domain.CursorDirection(req.Direction),
		},
	}

	result, cursorMetada, err := handler.institutionService.GetInstitutions(c.Request.Context(), params)
	if err != nil {
		response.DomainError(c, err)
	}
	response.List(c, "institutions fetched successfully", result, cursorMetada)
}

func (handler *InstitutionHandler) UpdateInstitution(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "institution id is invalid")
		return
	}

	var req request.UpdateInstitutionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	params := service.UpdateInstitutionParams{
		ID:    id,
		Name:  req.Name,
		Type:  institutiondomain.InstitutionType(req.Type[0]), //must update again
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
	ins, err := handler.institutionService.UpdateInstitution(c.Request.Context(), params)

	if err != nil {
		response.DomainError(c, err)
		return
	}
	response.OK(c, "institution updated successfully", ins)
}

func (handler *InstitutionHandler) UpdateInstitutionStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid institution id")
		return
	}

	// soft delete — update status to deleted
	params := service.UpdateInstitutionStatusParams{
		ID:     id,
		Status: institutiondomain.StatusDeleted,
	}

	if err := handler.institutionService.UpdateInstitutionStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "institution status updated successfully", nil)
}

func (handler *InstitutionHandler) UpgradeInstitutionPlan(c *gin.Context) {
	// future release
	response.OK(c, "coming soon", nil)
}

func (handler *InstitutionHandler) DeleteInstitutionById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, response.ErrCodeBadRequest, "invalid institution id")
		return
	}

	// soft delete — update status to deleted
	params := service.UpdateInstitutionStatusParams{
		ID:     id,
		Status: institutiondomain.StatusDeleted,
	}

	if err := handler.institutionService.UpdateInstitutionStatus(c.Request.Context(), params); err != nil {
		response.DomainError(c, err)
		return
	}

	response.OK(c, "institution deleted successfully", nil)
}
