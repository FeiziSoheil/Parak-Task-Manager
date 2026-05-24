package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"geo-task-manager/internal/domain"
	"geo-task-manager/pkg/database"
)

// Compile-time check: MongoDashboardRepository implements domain.DashboardRepository.
var _ domain.DashboardRepository = (*MongoDashboardRepository)(nil)

type MongoDashboardRepository struct {
	users    *mongo.Collection
	projects *mongo.Collection
	tasks    *mongo.Collection
}

func NewMongoDashboardRepository(db *database.MongoDB) *MongoDashboardRepository {
	return &MongoDashboardRepository{
		users:    db.Collection("users"),
		projects: db.Collection("projects"),
		tasks:    db.Collection("tasks"),
	}
}

func (r *MongoDashboardRepository) AdminKPIs() (*domain.AdminKPIs, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	users, err := r.users.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	projects, err := r.projects.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	tasks, err := r.tasks.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
	}
	cursor, err := r.tasks.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	byStatus := map[domain.TaskStatus]int64{
		domain.TaskStatusTodo:       0,
		domain.TaskStatusInProgress: 0,
		domain.TaskStatusDone:       0,
	}
	for cursor.Next(ctx) {
		var row struct {
			Status string `bson:"_id"`
			Count  int64  `bson:"count"`
		}
		if err := cursor.Decode(&row); err != nil {
			return nil, err
		}
		byStatus[domain.TaskStatus(row.Status)] = row.Count
	}

	return &domain.AdminKPIs{
		TotalUsers:    users,
		TotalProjects: projects,
		TotalTasks:    tasks,
		TasksByStatus: byStatus,
	}, nil
}
