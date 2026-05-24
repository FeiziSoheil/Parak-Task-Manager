package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/pagination"
	"geo-task-manager/pkg/database"
)

const collectionName = "tasks"

type MongoTaskRepository struct {
	col *mongo.Collection
}

func NewMongoTaskRepository(db *database.MongoDB) *MongoTaskRepository {
	return &MongoTaskRepository{col: db.Collection(collectionName)}
}

type taskDocument struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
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

func (r *MongoTaskRepository) Create(t *domain.Task) error {
	ctx, cancel := r.ctx()
	defer cancel()

	doc := toDocument(t)
	if doc.ID.IsZero() {
		doc.ID = primitive.NewObjectID()
	}
	now := time.Now()
	doc.CreatedAt = now
	doc.UpdatedAt = now

	_, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return err
	}
	t.ID = doc.ID.Hex()
	t.CreatedAt = doc.CreatedAt
	t.UpdatedAt = doc.UpdatedAt
	return nil
}

func (r *MongoTaskRepository) GetByID(id string) (*domain.Task, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	var doc taskDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&doc), nil
}

func (r *MongoTaskRepository) Update(t *domain.Task) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(t.ID)
	if err != nil {
		return domain.ErrNotFound
	}
	t.UpdatedAt = time.Now()
	_, err = r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$set": bson.M{
			"title":        t.Title,
			"description":  t.Description,
			"assigned_to":  t.AssignedTo,
			"status":       string(t.Status),
			"priority":     string(t.Priority),
			"due_date":     t.DueDate,
			"updated_at":   t.UpdatedAt,
		},
	})
	return err
}

func (r *MongoTaskRepository) Delete(id string) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.ErrNotFound
	}
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MongoTaskRepository) List(filter domain.TaskListFilter) ([]domain.Task, int64, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	query := bson.M{}
	if filter.ProjectID != "" {
		query["project_id"] = filter.ProjectID
	}
	if filter.AssignedTo != "" {
		query["assigned_to"] = filter.AssignedTo
	}
	if filter.CreatedBy != "" {
		query["created_by"] = filter.CreatedBy
	}
	if filter.Status != nil {
		query["status"] = string(*filter.Status)
	}
	if filter.Priority != nil {
		query["priority"] = string(*filter.Priority)
	}

	params := pagination.Params{Page: filter.Page, Limit: filter.Limit}
	params.Normalize()

	total, err := r.col.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	sortField := "created_at"
	if filter.SortBy != "" {
		sortField = filter.SortBy
	}
	sortDir := -1
	if filter.SortOrder == "asc" {
		sortDir = 1
	}

	opts := options.Find().
		SetSkip(int64(params.Offset())).
		SetLimit(int64(params.Limit)).
		SetSort(bson.D{{Key: sortField, Value: sortDir}})

	cursor, err := r.col.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var docs []taskDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, err
	}
	tasks := make([]domain.Task, len(docs))
	for i := range docs {
		tasks[i] = *toDomain(&docs[i])
	}
	return tasks, total, nil
}

func (r *MongoTaskRepository) CountByStatus(projectID string) (map[domain.TaskStatus]int64, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	match := bson.M{}
	if projectID != "" {
		match["project_id"] = projectID
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
	}
	cursor, err := r.col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := map[domain.TaskStatus]int64{
		domain.TaskStatusTodo:       0,
		domain.TaskStatusInProgress: 0,
		domain.TaskStatusDone:       0,
	}
	for cursor.Next(ctx) {
		var row struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&row); err != nil {
			return nil, err
		}
		result[domain.TaskStatus(row.ID)] = row.Count
	}
	return result, cursor.Err()
}

func (r *MongoTaskRepository) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func toDocument(t *domain.Task) taskDocument {
	doc := taskDocument{
		Title:       t.Title,
		Description: t.Description,
		ProjectID:   t.ProjectID,
		AssignedTo:  t.AssignedTo,
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		DueDate:     t.DueDate,
		CreatedBy:   t.CreatedBy,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
	if t.ID != "" {
		if oid, err := primitive.ObjectIDFromHex(t.ID); err == nil {
			doc.ID = oid
		}
	}
	return doc
}

func toDomain(doc *taskDocument) *domain.Task {
	return &domain.Task{
		ID:          doc.ID.Hex(),
		Title:       doc.Title,
		Description: doc.Description,
		ProjectID:   doc.ProjectID,
		AssignedTo:  doc.AssignedTo,
		Status:      domain.TaskStatus(doc.Status),
		Priority:    domain.TaskPriority(doc.Priority),
		DueDate:     doc.DueDate,
		CreatedBy:   doc.CreatedBy,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}
