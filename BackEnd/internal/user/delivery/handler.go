package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/middleware"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/internal/shared/response"
	"geo-task-manager/internal/user/dto"
	"geo-task-manager/internal/user/mapper"
	"geo-task-manager/internal/user/usecase"
	"geo-task-manager/pkg/validator"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	{
		users.GET("/me", h.GetMe)
		users.PUT("/me", h.UpdateMe)
	}

	admin := rg.Group("/users")
	admin.Use(middleware.AdminOnly())
	{
		admin.POST("", h.Create)
		admin.GET("", h.List)
		admin.GET("/:id", h.GetByID)
		admin.PUT("/:id", h.Update)
		admin.DELETE("/:id", h.Delete)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	user, err := h.uc.Create(middleware.GetActor(c), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusCreated, response.OK(mapper.ToUserResponse(user)))
}

func (h *Handler) List(c *gin.Context) {
	var q dto.ListUsersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	users, meta, err := h.uc.List(middleware.GetActor(c), q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OKWithMeta(mapper.ToUserListResponse(users), meta))
}

func (h *Handler) GetByID(c *gin.Context) {
	user, err := h.uc.GetByID(middleware.GetActor(c), c.Param("id"))
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToUserResponse(user)))
}

func (h *Handler) Update(c *gin.Context) {
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	if err := validator.Validate(req); err != nil {
		ginutil.Error(c, err)
		return
	}
	user, err := h.uc.Update(middleware.GetActor(c), c.Param("id"), req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToUserResponse(user)))
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.uc.Delete(middleware.GetActor(c), c.Param("id")); err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.NoContent(c)
}

func (h *Handler) GetMe(c *gin.Context) {
	actor := middleware.GetActor(c)
	user, err := h.uc.GetByID(actor, actor.UserID)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToUserResponse(user)))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.Error(c, err)
		return
	}
	actor := middleware.GetActor(c)
	user, err := h.uc.Update(actor, actor.UserID, req)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(mapper.ToUserResponse(user)))
}
