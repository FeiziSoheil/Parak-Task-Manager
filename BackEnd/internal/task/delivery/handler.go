package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/middleware"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
	"geo-task-manager/internal/task/dto"
	"geo-task-manager/internal/task/mapper"
	"geo-task-manager/internal/task/usecase"
	"geo-task-manager/pkg/validator"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	tasks := rg.Group("/tasks")
	tasks.GET("", h.List)
	tasks.GET("/:id", h.GetByID)
	tasks.PATCH("/:id/status", h.UpdateStatus)

	admin := rg.Group("/tasks")
	admin.Use(middleware.AdminOnly())
	{
		admin.POST("", h.Create)
		admin.PUT("/:id", h.Update)
		admin.DELETE("/:id", h.Delete)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	actor := middleware.GetActor(c)
	task, err := h.uc.Create(actor, middleware.GetUserID(c), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusCreated, response.OK(mapper.ToResponse(task)))
}

func (h *Handler) List(c *gin.Context) {
	var q dto.ListTasksQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	tasks, meta, err := h.uc.List(middleware.GetActor(c), q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OKWithMeta(mapper.ToList(tasks), meta))
}

func (h *Handler) GetByID(c *gin.Context) {
	detail, err := h.uc.GetDetail(middleware.GetActor(c), c.Param("id"))
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToDetailResponse(
		detail.Task,
		detail.Project,
		detail.Assignee,
		detail.Creator,
		detail.ProjectTaskStats,
	)))
}

func (h *Handler) Update(c *gin.Context) {
	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	task, err := h.uc.Update(middleware.GetActor(c), c.Param("id"), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToResponse(task)))
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	var req dto.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	task, err := h.uc.UpdateStatus(middleware.GetActor(c), c.Param("id"), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToResponse(task)))
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.uc.Delete(middleware.GetActor(c), c.Param("id")); err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.NoContent(c)
}
