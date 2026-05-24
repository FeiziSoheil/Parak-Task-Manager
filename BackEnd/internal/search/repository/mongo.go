package repository

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/filters"
	"geo-task-manager/internal/shared/pagination"
	"geo-task-manager/pkg/database"
)

// Compile-time check: MongoSearchRepository implements domain.SearchRepository.
var _ domain.SearchRepository = (*MongoSearchRepository)(nil)

type MongoSearchRepository struct {
	tasks *mongo.Collection
}

func NewMongoSearchRepository(db *database.MongoDB) *MongoSearchRepository {
	return &MongoSearchRepository{tasks: db.Collection("tasks")}
}

type taskDoc struct {
	ID          primitive.ObjectID `bson:"_id"`
	Title       string             `bson:"title"`
	Description string             `bson:"description"`
	ProjectID   string             `bson:"project_id"`
	AssignedTo  string             `bson:"assigned_to"`
	Status      string             `bson:"status"`
	Priority    string             `bson:"priority"`
	DueDate     *time.Time         `bson:"due_date,omitempty"`
	CreatedBy   string             `bson:"created_by"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

func (r *MongoSearchRepository) SearchTasks(filter domain.TaskSearchFilter) ([]domain.Task, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	match := bson.M{}
	if filter.AssignedTo != "" {
		match["assigned_to"] = filter.AssignedTo
	}
	if filter.ProjectID != "" {
		match["project_id"] = filter.ProjectID
	}
	if filter.Status != nil {
		match["status"] = string(*filter.Status)
	}
	if filter.Priority != nil {
		match["priority"] = string(*filter.Priority)
	}
	if filter.Query != "" {
		pattern := regexp.QuoteMeta(filter.Query)
		match["$or"] = bson.A{
			bson.M{"title": bson.M{"$regex": pattern, "$options": "i"}},
			bson.M{"description": bson.M{"$regex": pattern, "$options": "i"}},
		}
	}

	pipeline := mongo.Pipeline{{{Key: "$match", Value: match}}}

	if filter.Province != "" || filter.City != "" {
		assigneeMatch := bson.M{}
		if filter.Province != "" {
			assigneeMatch["assignee.province"] = bson.M{
				"$regex":   "^" + regexp.QuoteMeta(filter.Province) + "$",
				"$options": "i",
			}
		}
		if filter.City != "" {
			assigneeMatch["assignee.city"] = bson.M{
				"$regex":   "^" + regexp.QuoteMeta(filter.City) + "$",
				"$options": "i",
			}
		}
		pipeline = append(pipeline,
			bson.D{{Key: "$addFields", Value: bson.M{
				"assigned_oid": bson.M{
					"$convert": bson.M{
						"input":   "$assigned_to",
						"to":      "objectId",
						"onError": nil,
						"onNull":  nil,
					},
				},
			}}},
			bson.D{{Key: "$match", Value: bson.M{"assigned_oid": bson.M{"$ne": nil}}}},
			bson.D{{Key: "$lookup", Value: bson.M{
				"from": "users", "localField": "assigned_oid", "foreignField": "_id", "as": "assignee",
			}}},
			bson.D{{Key: "$unwind", Value: "$assignee"}},
			bson.D{{Key: "$match", Value: assigneeMatch}},
		)
	}

	countPipeline := append(pipeline, bson.D{{Key: "$count", Value: "total"}})
	countCur, err := r.tasks.Aggregate(ctx, countPipeline)
	if err != nil {
		return nil, 0, err
	}
	var counts []struct {
		Total int64 `bson:"total"`
	}
	_ = countCur.All(ctx, &counts)
	countCur.Close(ctx)
	var total int64
	if len(counts) > 0 {
		total = counts[0].Total
	}

	params := pagination.Params{Page: filter.Page, Limit: filter.Limit}
	params.Normalize()

	sortField := filter.SortBy
	if sortField == "" {
		sortField = "created_at"
	}
	sortDir := -1
	if filter.SortOrder == filters.SortAsc {
		sortDir = 1
	}

	pipeline = append(pipeline,
		bson.D{{Key: "$sort", Value: bson.D{{Key: sortField, Value: sortDir}}}},
		bson.D{{Key: "$skip", Value: params.Offset()}},
		bson.D{{Key: "$limit", Value: params.Limit}},
	)

	cursor, err := r.tasks.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var docs []taskDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, err
	}
	return toDomainList(docs), total, nil
}

func toDomainList(docs []taskDoc) []domain.Task {
	tasks := make([]domain.Task, len(docs))
	for i, d := range docs {
		tasks[i] = domain.Task{
			ID:          d.ID.Hex(),
			Title:       d.Title,
			Description: d.Description,
			ProjectID:   d.ProjectID,
			AssignedTo:  d.AssignedTo,
			Status:      domain.TaskStatus(d.Status),
			Priority:    domain.TaskPriority(d.Priority),
			DueDate:     d.DueDate,
			CreatedBy:   d.CreatedBy,
			CreatedAt:   d.CreatedAt,
			UpdatedAt:   d.UpdatedAt,
		}
	}
	return tasks
}
