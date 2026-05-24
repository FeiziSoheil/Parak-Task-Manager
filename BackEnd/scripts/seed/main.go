// Seed creates the initial admin user when the database is empty.
//
// Usage:
//
//	go run ./scripts/seed
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"geo-task-manager/internal/domain"
	userrepo "geo-task-manager/internal/user/repository"
	"geo-task-manager/pkg/config"
	"geo-task-manager/pkg/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.MongoDB.Timeout)
	defer cancel()

	mongo, err := database.NewMongoDB(ctx, cfg.MongoDB)
	if err != nil {
		log.Fatal(err)
	}
	defer mongo.Close(ctx)

	if err := mongo.EnsureIndexes(ctx); err != nil {
		log.Fatal(err)
	}

	repo := userrepo.NewMongoUserRepository(mongo)
	email := envOr("SEED_ADMIN_EMAIL", "admin@example.com")
	password := envOr("SEED_ADMIN_PASSWORD", "admin12345")

	if _, err := repo.GetByEmail(email); err == nil {
		fmt.Printf("admin already exists: %s\n", email)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	admin := &domain.User{
		FullName:     envOr("SEED_ADMIN_NAME", "System Admin"),
		Email:        strings.ToLower(email),
		PasswordHash: string(hash),
		Role:         domain.RoleAdmin,
		Province:     envOr("SEED_ADMIN_PROVINCE", "Tehran"),
		City:         envOr("SEED_ADMIN_CITY", "Tehran"),
		Location:     domain.NewGeoLocation(51.3890, 35.6892),
	}
	if err := repo.Create(admin); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("admin created: %s (id=%s)\n", admin.Email, admin.ID)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
