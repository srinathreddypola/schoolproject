package response

import (
	"errors"
	"imsdemo/internal/domain/branchdomain"
	"imsdemo/internal/domain/institutiondomain"
	"imsdemo/internal/domain/rolesdomain"
	"imsdemo/internal/domain/userdomain"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// DomainError maps domain errors to correct HTTP responses
func DomainError(c *gin.Context, err error) {
	switch {
	// institution
	case errors.Is(err, institutiondomain.ErrInstitutionNotFound):
		NotFound(c, ErrCodeInstitutionNotFound, err.Error())
	case errors.Is(err, institutiondomain.ErrInstitutionAlreadyExists):
		Conflict(c, ErrCodeInstitutionAlreadyExists, err.Error())
	case errors.Is(err, institutiondomain.ErrInstitutionCodeTaken):
		Conflict(c, ErrCodeInstitutionCodeTaken, err.Error())
	case errors.Is(err, institutiondomain.ErrInstitutionSuspended):
		Forbidden(c, err.Error())
	case errors.Is(err, institutiondomain.ErrInstitutionDeleted):
		NotFound(c, ErrCodeInstitutionDeleted, err.Error())

	// branch
	case errors.Is(err, branchdomain.ErrBranchNotFound):
		NotFound(c, ErrCodeBranchNotFound, err.Error())
	case errors.Is(err, branchdomain.ErrBranchAlreadyExists):
		Conflict(c, ErrCodeBranchAlreadyExists, err.Error())
	case errors.Is(err, branchdomain.ErrBranchSuspended):
		Forbidden(c, err.Error())
	case errors.Is(err, branchdomain.ErrBranchDeleted):
		NotFound(c, ErrCodeBranchDeleted, err.Error())

	// user
	case errors.Is(err, userdomain.ErrUserNotFound):
		NotFound(c, ErrCodeUserNotFound, err.Error())
	case errors.Is(err, userdomain.ErrUserAlreadyExists):
		Conflict(c, ErrCodeUserAlreadyExists, err.Error())
	case errors.Is(err, userdomain.ErrEmailAlreadyTaken):
		Conflict(c, ErrCodeEmailTaken, err.Error())
	case errors.Is(err, userdomain.ErrPhoneAlreadyTaken):
		Conflict(c, ErrCodePhoneTaken, err.Error())
	case errors.Is(err, userdomain.ErrUserSuspended):
		Forbidden(c, err.Error())
	case errors.Is(err, userdomain.ErrUserDeleted):
		NotFound(c, ErrCodeUserDeleted, err.Error())
	case errors.Is(err, userdomain.ErrUserRoleAlreadyAssigned):
		Conflict(c, ErrCodeRoleAlreadyAssigned, err.Error())
	case errors.Is(err, userdomain.ErrCannotRevokeDefaultRole):
		Forbidden(c, err.Error())
	case errors.Is(err, userdomain.ErrUnauthorizedRoleAssign):
		Forbidden(c, err.Error())

	// roles
	case errors.Is(err, rolesdomain.ErrRoleNotFound):
		NotFound(c, ErrCodeRoleNotFound, err.Error())
	case errors.Is(err, rolesdomain.ErrSystemRoleModify):
		Forbidden(c, err.Error())
	case errors.Is(err, rolesdomain.ErrSystemRoleDelete):
		Forbidden(c, err.Error())

	default:
		InternalError(c)
	}
}

// fieldErrorMessage returns human readable message per validation tag
func fieldErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "invalid email format"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	case "uuid":
		return "invalid uuid format"
	case "url":
		return "invalid url format"
	case "oneof":
		return "invalid value, allowed: " + fe.Param()
	default:
		return "invalid value"
	}
}
