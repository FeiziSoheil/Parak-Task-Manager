package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/middleware"
	"geo-task-manager/internal/search/dto"
	"geo-task-manager/internal/search/usecase"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
	taskmapper "geo-task-manager/internal/task/mapper"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/search/tasks", h.SearchTasks)
}

func (h *Handler) SearchTasks(c *gin.Context) {
	var q dto.SearchTasksQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	tasks, meta, err := h.uc.Search(middleware.GetActor(c), q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OKWithMeta(taskmapper.ToList(tasks), meta))
}
