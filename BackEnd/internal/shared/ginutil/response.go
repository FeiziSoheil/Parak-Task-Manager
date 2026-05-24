package ginutil

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	apperrors "geo-task-manager/internal/shared/errors"
	"geo-task-manager/internal/shared/response"
)

func JSON(c *gin.Context, status int, body any) {
	c.JSON(status, body)
}

func Success(c *gin.Context, status int, body any) {
	c.JSON(status, body)
}

func Error(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.HTTPStatus, response.Fail(string(appErr.Code), appErr.Message))
		return
	}
	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		c.JSON(http.StatusBadRequest, response.Fail(string(apperrors.CodeValidation), valErrs.Error()))
		return
	}
	// Gin binding errors
	if err.Error() == "EOF" || strings.Contains(err.Error(), "cannot unmarshal") ||
		strings.Contains(err.Error(), "invalid character") || strings.Contains(err.Error(), "binding") {
		c.JSON(http.StatusBadRequest, response.Fail(string(apperrors.CodeValidation), err.Error()))
		return
	}
	appErr = apperrors.FromDomain(err)
	c.JSON(appErr.HTTPStatus, response.Fail(string(appErr.Code), appErr.Message))
}

func AbortError(c *gin.Context, err error) {
	Error(c, err)
	c.Abort()
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
