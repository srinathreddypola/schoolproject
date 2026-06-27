// api/response/helpers.go
package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// SuccessResponse sends a 200 OK response
func OK(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// CreatedResponse sends a 201 Created response
func Created(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ListResponse sends a 200 OK response with cursor pagination meta
func List(c *gin.Context, message string, data interface{}, cursor *CursorMeta) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    &Meta{Cursor: cursor},
	})
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
	c.JSON(http.StatusNoContent, nil)
}

// ------- error responses -------

func BadRequest(c *gin.Context, code string, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Success: false,
		Message: message,
		Error:   &ErrorDetail{Code: code},
	})
}

func NotFound(c *gin.Context, code string, message string) {
	c.JSON(http.StatusNotFound, Response{
		Success: false,
		Message: message,
		Error:   &ErrorDetail{Code: code},
	})
}

func Conflict(c *gin.Context, code string, message string) {
	c.JSON(http.StatusConflict, Response{
		Success: false,
		Message: message,
		Error:   &ErrorDetail{Code: code},
	})
}

func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Success: false,
		Message: message,
		Error:   &ErrorDetail{Code: ErrCodeUnauthorized},
	})
}

func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Success: false,
		Message: message,
		Error:   &ErrorDetail{Code: ErrCodeForbidden},
	})
}

func InternalError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Message: "something went wrong, please try again later",
		Error:   &ErrorDetail{Code: ErrCodeInternalServer},
	})
}

// ValidationError parses go-playground/validator errors into field level details
func ValidationError(c *gin.Context, err error) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		details := make(map[string]string, len(ve))
		for _, fe := range ve {
			details[fe.Field()] = fieldErrorMessage(fe)
		}
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Message: "validation failed",
			Error: &ErrorDetail{
				Code:    ErrCodeValidation,
				Details: details,
			},
		})
		return
	}
	BadRequest(c, ErrCodeBadRequest, err.Error())
}
