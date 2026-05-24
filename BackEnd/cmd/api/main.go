package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"geo-task-manager/internal/app"
	"geo-task-manager/pkg/config"
	"geo-task-manager/pkg/database"
	"geo-task-manager/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.New(cfg.App.Env)
	if err != nil {
		panic(err)
	}
	defer logger.Sync(log)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.MongoDB.Timeout)
	defer cancel()

	mongo, err := database.NewMongoDB(ctx, cfg.MongoDB)
	if err != nil {
		log.Fatal("mongodb connection failed", zap.Error(err))
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = mongo.Close(shutdownCtx)
	}()

	if err := mongo.EnsureIndexes(ctx); err != nil {
		log.Fatal("mongodb indexes failed", zap.Error(err))
	}

	redis := database.NewRedis(cfg.Redis)
	if err := redis.Ping(ctx); err != nil {
		log.Warn("redis unavailable", zap.Error(err))
	} else {
		defer func() { _ = redis.Close() }()
	}

	server := app.New(cfg, log, mongo, redis)
	if err := server.Setup(); err != nil {
		log.Fatal("server setup failed", zap.Error(err))
	}

	go func() {
		if err := server.Run(); err != nil {
			log.Fatal("server run failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown failed", zap.Error(err))
	}
}
