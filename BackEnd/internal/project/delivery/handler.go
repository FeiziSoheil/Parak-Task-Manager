package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/middleware"
	"geo-task-manager/internal/project/dto"
	"geo-task-manager/internal/project/mapper"
	"geo-task-manager/internal/project/presentation"
	"geo-task-manager/internal/project/usecase"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
	"geo-task-manager/pkg/validator"
)

type Handler struct {
	uc      *usecase.Usecase
	members *presentation.MemberResolver
}

func NewHandler(uc *usecase.Usecase, members *presentation.MemberResolver) *Handler {
	return &Handler{uc: uc, members: members}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	projects := rg.Group("/projects")
	projects.GET("", h.List)
	projects.GET("/:id", h.GetByID)

	admin := rg.Group("/projects")
	admin.Use(middleware.AdminOnly())
	{
		admin.POST("", h.Create)
		admin.PUT("/:id", h.Update)
		admin.DELETE("/:id", h.Delete)
		admin.POST("/:id/members", h.AddMember)
		admin.DELETE("/:id/members/:userId", h.RemoveMember)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	actor := middleware.GetActor(c)
	project, err := h.uc.Create(actor, middleware.GetUserID(c), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusCreated, response.OK(mapper.ToResponse(project, h.members.ForProject(project.Members))))
}

func (h *Handler) List(c *gin.Context) {
	var q dto.ListProjectsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	actor := middleware.GetActor(c)
	projects, meta, err := h.uc.List(actor, q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OKWithMeta(mapper.ToList(projects, h.members.ForProjects(projects)), meta))
}

func (h *Handler) GetByID(c *gin.Context) {
	actor := middleware.GetActor(c)
	project, err := h.uc.GetByID(actor, c.Param("id"))
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToResponse(project, h.members.ForProject(project.Members))))
}

func (h *Handler) Update(c *gin.Context) {
	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	actor := middleware.GetActor(c)
	project, err := h.uc.Update(actor, c.Param("id"), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToResponse(project, h.members.ForProject(project.Members))))
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.uc.Delete(middleware.GetActor(c), c.Param("id")); err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.NoContent(c)
}

func (h *Handler) AddMember(c *gin.Context) {
	var req dto.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := h.uc.AddMember(middleware.GetActor(c), c.Param("id"), req); err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.NoContent(c)
}

func (h *Handler) RemoveMember(c *gin.Context) {
	if err := h.uc.RemoveMember(middleware.GetActor(c), c.Param("id"), c.Param("userId")); err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.NoContent(c)
}
