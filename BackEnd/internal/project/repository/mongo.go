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

const collectionName = "projects"

type MongoProjectRepository struct {
	col *mongo.Collection
}

func NewMongoProjectRepository(db *database.MongoDB) *MongoProjectRepository {
	return &MongoProjectRepository{col: db.Collection(collectionName)}
}

type projectDocument struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Title       string             `bson:"title"`
	Description string             `bson:"description"`
	CreatedBy   string             `bson:"created_by"`
	Members     []string           `bson:"members"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

func (r *MongoProjectRepository) Create(p *domain.Project) error {
	ctx, cancel := r.ctx()
	defer cancel()

	doc := toDocument(p)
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
	p.ID = doc.ID.Hex()
	p.CreatedAt = doc.CreatedAt
	p.UpdatedAt = doc.UpdatedAt
	return nil
}

func (r *MongoProjectRepository) GetByID(id string) (*domain.Project, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	var doc projectDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&doc), nil
}

func (r *MongoProjectRepository) Update(p *domain.Project) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(p.ID)
	if err != nil {
		return domain.ErrNotFound
	}
	p.UpdatedAt = time.Now()
	_, err = r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$set": bson.M{
			"title":       p.Title,
			"description": p.Description,
			"members":     p.Members,
			"updated_at":  p.UpdatedAt,
		},
	})
	return err
}

func (r *MongoProjectRepository) Delete(id string) error {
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

func (r *MongoProjectRepository) List(filter domain.ProjectListFilter) ([]domain.Project, int64, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	query := bson.M{}
	if filter.CreatedBy != "" {
		query["created_by"] = filter.CreatedBy
	}
	if filter.MemberID != "" {
		query["members"] = filter.MemberID
	}

	params := pagination.Params{Page: filter.Page, Limit: filter.Limit}
	params.Normalize()

	total, err := r.col.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSkip(int64(params.Offset())).
		SetLimit(int64(params.Limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.col.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var docs []projectDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, err
	}
	projects := make([]domain.Project, len(docs))
	for i := range docs {
		projects[i] = *toDomain(&docs[i])
	}
	return projects, total, nil
}

func (r *MongoProjectRepository) AddMember(projectID, userID string) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(projectID)
	if err != nil {
		return domain.ErrNotFound
	}
	res, err := r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$addToSet": bson.M{"members": userID},
		"$set":      bson.M{"updated_at": time.Now()},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MongoProjectRepository) RemoveMember(projectID, userID string) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(projectID)
	if err != nil {
		return domain.ErrNotFound
	}
	res, err := r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$pull": bson.M{"members": userID},
		"$set":  bson.M{"updated_at": time.Now()},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MongoProjectRepository) IsMember(projectID, userID string) (bool, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(projectID)
	if err != nil {
		return false, domain.ErrNotFound
	}
	count, err := r.col.CountDocuments(ctx, bson.M{
		"_id":     oid,
		"members": userID,
	})
	return count > 0, err
}

func (r *MongoProjectRepository) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func toDocument(p *domain.Project) projectDocument {
	doc := projectDocument{
		Title:       p.Title,
		Description: p.Description,
		CreatedBy:   p.CreatedBy,
		Members:     p.Members,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	if p.ID != "" {
		if oid, err := primitive.ObjectIDFromHex(p.ID); err == nil {
			doc.ID = oid
		}
	}
	return doc
}

func toDomain(doc *projectDocument) *domain.Project {
	return &domain.Project{
		ID:          doc.ID.Hex(),
		Title:       doc.Title,
		Description: doc.Description,
		CreatedBy:   doc.CreatedBy,
		Members:     doc.Members,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}
