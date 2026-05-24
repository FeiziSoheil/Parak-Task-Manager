package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	authdelivery "geo-task-manager/internal/auth/delivery"
	authusecase "geo-task-manager/internal/auth/usecase"
	dashboarddelivery "geo-task-manager/internal/dashboard/delivery"
	dashboardrepo "geo-task-manager/internal/dashboard/repository"
	dashboardusecase "geo-task-manager/internal/dashboard/usecase"
	geoanalyticsdelivery "geo-task-manager/internal/geoanalytics/delivery"
	geoanalyticsrepo "geo-task-manager/internal/geoanalytics/repository"
	geoanalyticsusecase "geo-task-manager/internal/geoanalytics/usecase"
	"geo-task-manager/internal/middleware"
	projectdelivery "geo-task-manager/internal/project/delivery"
	projectpresentation "geo-task-manager/internal/project/presentation"
	projectrepo "geo-task-manager/internal/project/repository"
	projectusecase "geo-task-manager/internal/project/usecase"
	searchdelivery "geo-task-manager/internal/search/delivery"
	searchrepo "geo-task-manager/internal/search/repository"
	searchusecase "geo-task-manager/internal/search/usecase"
	"geo-task-manager/internal/shared/constants"
	taskdelivery "geo-task-manager/internal/task/delivery"
	taskrepo "geo-task-manager/internal/task/repository"
	taskusecase "geo-task-manager/internal/task/usecase"
	userdelivery "geo-task-manager/internal/user/delivery"
	userrepo "geo-task-manager/internal/user/repository"
	userusecase "geo-task-manager/internal/user/usecase"
	"geo-task-manager/pkg/config"
	"geo-task-manager/pkg/database"
	"geo-task-manager/pkg/token"
)

type Server struct {
	cfg    *config.Config
	log    *zap.Logger
	mongo  *database.MongoDB
	redis  *database.Redis
	engine *gin.Engine
	http   *http.Server
}

func New(cfg *config.Config, log *zap.Logger, mongo *database.MongoDB, redis *database.Redis) *Server {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()
	return &Server{cfg: cfg, log: log, mongo: mongo, redis: redis, engine: engine}
}

func (s *Server) Setup() error {
	s.engine.Use(middleware.Recovery(s.log))
	s.engine.Use(middleware.Logger(s.log))
	s.engine.Use(middleware.RateLimit(200, time.Minute))
	s.engine.Use(cors.New(cors.Config{
		AllowOrigins:     s.cfg.CORS.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	s.engine.GET("/health", s.health)

	userRepo := userrepo.NewMongoUserRepository(s.mongo)
	projectRepo := projectrepo.NewMongoProjectRepository(s.mongo)
	taskRepo := taskrepo.NewMongoTaskRepository(s.mongo)
	searchRepository := searchrepo.NewMongoSearchRepository(s.mongo)
	geoRepo := geoanalyticsrepo.NewMongoGeoRepository(s.mongo)
	dashboardRepository := dashboardrepo.NewMongoDashboardRepository(s.mongo)

	tokenSvc := token.NewService(s.cfg.JWT)

	userUC := userusecase.New(userRepo)
	projectUC := projectusecase.New(projectRepo, userRepo)
	taskUC := taskusecase.New(taskRepo, searchRepository, projectRepo, userRepo)
	authUC := authusecase.New(userRepo, tokenSvc)
	searchUC := searchusecase.New(searchRepository)
	geoUC := geoanalyticsusecase.New(geoRepo)
	dashboardUC := dashboardusecase.New(dashboardRepository)

	v1 := s.engine.Group(constants.APIPrefix)

	authdelivery.NewHandler(authUC).RegisterRoutes(v1)

	protected := v1.Group("")
	protected.Use(middleware.Auth(tokenSvc))

	userdelivery.NewHandler(userUC).RegisterRoutes(protected)
	memberResolver := projectpresentation.NewMemberResolver(userRepo)
	projectdelivery.NewHandler(projectUC, memberResolver).RegisterRoutes(protected)
	taskdelivery.NewHandler(taskUC).RegisterRoutes(protected)
	searchdelivery.NewHandler(searchUC).RegisterRoutes(protected)

	admin := protected.Group("")
	admin.Use(middleware.AdminOnly())
	geoanalyticsdelivery.NewHandler(geoUC).RegisterRoutes(admin)
	dashboarddelivery.NewHandler(dashboardUC).RegisterRoutes(admin)

	s.http = &http.Server{
		Addr:         s.cfg.ServerAddress(),
		Handler:      s.engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	return nil
}

func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	status := gin.H{"status": "ok", "mongo": "ok", "redis": "ok"}
	code := http.StatusOK

	if err := database.PingMongo(ctx, s.mongo); err != nil {
		status["mongo"] = err.Error()
		code = http.StatusServiceUnavailable
	}
	if err := s.redis.Ping(ctx); err != nil {
		status["redis"] = err.Error()
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, status)
}

func (s *Server) Run() error {
	s.log.Info("server starting", zap.String("addr", s.cfg.ServerAddress()))
	if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
