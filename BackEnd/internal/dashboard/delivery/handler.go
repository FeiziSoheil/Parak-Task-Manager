package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/dashboard/mapper"
	"geo-task-manager/internal/dashboard/usecase"
	"geo-task-manager/internal/middleware"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/analytics/dashboard", h.Admin)
}

func (h *Handler) Admin(c *gin.Context) {
	kpis, err := h.uc.AdminKPIs(middleware.GetActor(c))
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToAdminDashboard(kpis)))
}
