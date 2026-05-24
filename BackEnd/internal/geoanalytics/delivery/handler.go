package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/geoanalytics/dto"
	geamapper "geo-task-manager/internal/geoanalytics/mapper"
	"geo-task-manager/internal/geoanalytics/usecase"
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
	rg.GET("/analytics/geo", h.GetGeoStats)
	rg.GET("/analytics/geo/location", h.GetLocationDetail)
}

func (h *Handler) GetGeoStats(c *gin.Context) {
	var q dto.GeoAnalyticsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	stats, err := h.uc.GetStats(middleware.GetActor(c), q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OK(geamapper.ToProvinceStatsList(stats)))
}

func (h *Handler) GetLocationDetail(c *gin.Context) {
	var q dto.LocationDetailQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ginutil.Error(c, err)
		return
	}
	detail, meta, err := h.uc.GetLocationDetail(middleware.GetActor(c), q)
	if err != nil {
		ginutil.Error(c, err)
		return
	}
	ginutil.Success(c, http.StatusOK, response.OKWithMeta(geamapper.ToLocationDetailResponse(detail), meta))
}
