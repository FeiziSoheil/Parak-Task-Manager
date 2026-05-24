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
	"geo-task-manager/internal/shared/location"
	"geo-task-manager/internal/shared/pagination"
	"geo-task-manager/pkg/database"
)

const collectionName = "users"

type MongoUserRepository struct {
	col *mongo.Collection
}

func NewMongoUserRepository(db *database.MongoDB) *MongoUserRepository {
	return &MongoUserRepository{col: db.Collection(collectionName)}
}

type userDocument struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	FullName     string             `bson:"full_name"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"password_hash"`
	Role         string             `bson:"role"`
	Province     string             `bson:"province"`
	City         string             `bson:"city"`
	Location     locationDocument   `bson:"location"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type locationDocument struct {
	Type        string    `bson:"type"`
	Coordinates []float64 `bson:"coordinates"`
}

func (r *MongoUserRepository) Create(user *domain.User) error {
	ctx, cancel := r.ctx()
	defer cancel()

	doc := toDocument(user)
	if doc.ID.IsZero() {
		doc.ID = primitive.NewObjectID()
	}
	now := time.Now()
	doc.CreatedAt = now
	doc.UpdatedAt = now

	_, err := r.col.InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrAlreadyExists
	}
	if err != nil {
		return err
	}
	user.ID = doc.ID.Hex()
	user.CreatedAt = doc.CreatedAt
	user.UpdatedAt = doc.UpdatedAt
	return nil
}

func (r *MongoUserRepository) GetByID(id string) (*domain.User, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	var doc userDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&doc), nil
}

func (r *MongoUserRepository) GetByIDs(ids []string) (map[string]*domain.User, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	oids := make([]primitive.ObjectID, 0, len(ids))
	for _, id := range ids {
		oid, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			continue
		}
		oids = append(oids, oid)
	}
	if len(oids) == 0 {
		return map[string]*domain.User{}, nil
	}

	cursor, err := r.col.Find(ctx, bson.M{"_id": bson.M{"$in": oids}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var docs []userDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make(map[string]*domain.User, len(docs))
	for i := range docs {
		u := toDomain(&docs[i])
		out[u.ID] = u
	}
	return out, nil
}

func (r *MongoUserRepository) GetByEmail(email string) (*domain.User, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	var doc userDocument
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&doc), nil
}

func (r *MongoUserRepository) Update(user *domain.User) error {
	ctx, cancel := r.ctx()
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(user.ID)
	if err != nil {
		return domain.ErrNotFound
	}
	user.UpdatedAt = time.Now()
	doc := toDocument(user)
	_, err = r.col.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$set": bson.M{
			"full_name":     doc.FullName,
			"email":         doc.Email,
			"password_hash": doc.PasswordHash,
			"role":          doc.Role,
			"province":      doc.Province,
			"city":          doc.City,
			"location":      doc.Location,
			"updated_at":    user.UpdatedAt,
		},
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *MongoUserRepository) Delete(id string) error {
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

func (r *MongoUserRepository) List(filter domain.UserListFilter) ([]domain.User, int64, error) {
	ctx, cancel := r.ctx()
	defer cancel()

	query := bson.M{}
	if filter.Role != nil {
		query["role"] = string(*filter.Role)
	}
	location.MergeMatch(query, filter.Province, filter.City)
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

	var docs []userDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, err
	}

	users := make([]domain.User, len(docs))
	for i := range docs {
		users[i] = *toDomain(&docs[i])
	}
	return users, total, nil
}

func (r *MongoUserRepository) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func toDocument(u *domain.User) userDocument {
	doc := userDocument{
		FullName:     u.FullName,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         string(u.Role),
		Province:     u.Province,
		City:         u.City,
		Location: locationDocument{
			Type:        u.Location.Type,
			Coordinates: u.Location.Coordinates,
		},
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
	if u.ID != "" {
		if oid, err := primitive.ObjectIDFromHex(u.ID); err == nil {
			doc.ID = oid
		}
	}
	return doc
}

func toDomain(doc *userDocument) *domain.User {
	return &domain.User{
		ID:           doc.ID.Hex(),
		FullName:     doc.FullName,
		Email:        doc.Email,
		PasswordHash: doc.PasswordHash,
		Role:         domain.Role(doc.Role),
		Province:     doc.Province,
		City:         doc.City,
		Location: domain.GeoLocation{
			Type:        doc.Location.Type,
			Coordinates: doc.Location.Coordinates,
		},
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}
}
