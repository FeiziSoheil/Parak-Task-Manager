package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/auth/dto"
	"geo-task-manager/internal/auth/usecase"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
	"geo-task-manager/pkg/validator"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", h.Login)
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	token, err := h.uc.Login(req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(dto.LoginResponse{Token: token}))
}
