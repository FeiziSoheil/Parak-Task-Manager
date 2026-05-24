package repository

import (
	"context"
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

// Compile-time check: MongoGeoRepository implements domain.GeoAnalyticsRepository.
var _ domain.GeoAnalyticsRepository = (*MongoGeoRepository)(nil)

type MongoGeoRepository struct {
	users *mongo.Collection
	tasks *mongo.Collection
}

func NewMongoGeoRepository(db *database.MongoDB) *MongoGeoRepository {
	return &MongoGeoRepository{
		users: db.Collection("users"),
		tasks: db.Collection("tasks"),
	}
}

func (r *MongoGeoRepository) AggregateLocations(filter domain.GeoFilter) ([]domain.ProvinceStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	userMatch := bson.M{"role": string(domain.RoleUser)}
	location.MergeMatch(userMatch, filter.Province, filter.City)

	coordSize := bson.M{"$size": bson.M{"$ifNull": bson.A{"$location.coordinates", bson.A{}}}}
	hasCoords := bson.M{"$gte": bson.A{coordSize, 2}}

	userPipeline := mongo.Pipeline{}
	if filter.UsesGeospatialQuery() {
		maxDistance := filter.RadiusKm * 1000
		userPipeline = append(userPipeline, bson.D{{Key: "$geoNear", Value: bson.M{
			"near": bson.M{
				"type":        "Point",
				"coordinates": bson.A{filter.NearLng, filter.NearLat},
			},
			"distanceField": "dist_meters",
			"maxDistance":   maxDistance,
			"spherical":     true,
			"query":         userMatch,
		}}})
	} else {
		userPipeline = append(userPipeline, bson.D{{Key: "$match", Value: userMatch}})
	}
	userPipeline = append(userPipeline,
		bson.D{{Key: "$addFields", Value: bson.M{
			"_lat": bson.M{
				"$cond": bson.A{
					hasCoords,
					bson.M{"$arrayElemAt": bson.A{"$location.coordinates", 1}},
					nil,
				},
			},
			"_lng": bson.M{
				"$cond": bson.A{
					hasCoords,
					bson.M{"$arrayElemAt": bson.A{"$location.coordinates", 0}},
					nil,
				},
			},
		}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id":       locationGroupID(filter.Province),
			"users":     bson.M{"$sum": 1},
			"user_ids":  bson.M{"$push": bson.M{"$toString": "$_id"}},
			"latitude":  bson.M{"$avg": "$_lat"},
			"longitude": bson.M{"$avg": "$_lng"},
		}}},
	)

	userCursor, err := r.users.Aggregate(ctx, userPipeline)
	if err != nil {
		return nil, err
	}
	defer userCursor.Close(ctx)

	type userGroup struct {
		ID        bson.Raw `bson:"_id"`
		Users     int64    `bson:"users"`
		UserIDs   []string `bson:"user_ids"`
		Latitude  float64  `bson:"latitude"`
		Longitude float64  `bson:"longitude"`
	}

	var userGroups []userGroup
	if err := userCursor.All(ctx, &userGroups); err != nil {
		return nil, err
	}

	results := make([]domain.ProvinceStats, 0, len(userGroups))
	for _, g := range userGroups {
		province, city := parseLocationGroupID(g.ID)
		stats := domain.ProvinceStats{
			Province: province,
			City:     city,
			Users:    g.Users,
		}
		applyCoords(&stats, g.Latitude, g.Longitude)

		taskMatch := bson.M{"assigned_to": bson.M{"$in": g.UserIDs}}
		taskPipeline := mongo.Pipeline{
			{{Key: "$match", Value: taskMatch}},
			{{Key: "$group", Value: bson.M{
				"_id":   "$status",
				"count": bson.M{"$sum": 1},
			}}},
		}
		taskCursor, err := r.tasks.Aggregate(ctx, taskPipeline)
		if err != nil {
			return nil, err
		}
		for taskCursor.Next(ctx) {
			var row struct {
				Status string `bson:"_id"`
				Count  int64  `bson:"count"`
			}
			if err := taskCursor.Decode(&row); err != nil {
				taskCursor.Close(ctx)
				return nil, err
			}
			stats.Tasks += row.Count
			switch row.Status {
			case "DONE":
				stats.Done = row.Count
			case "IN_PROGRESS":
				stats.InProgress = row.Count
			case "TODO":
				stats.Todo = row.Count
			}
		}
		taskCursor.Close(ctx)
		results = append(results, stats)
	}
	return results, nil
}

type locationUserDoc struct {
	ID           primitive.ObjectID `bson:"_id"`
	FullName     string             `bson:"full_name"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"password_hash"`
	Role         string             `bson:"role"`
	Province     string             `bson:"province"`
	City         string             `bson:"city"`
	Location     locationDoc        `bson:"location"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type locationDoc struct {
	Type        string    `bson:"type"`
	Coordinates []float64 `bson:"coordinates"`
}

type locationTaskDoc struct {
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

// locationGroupID chooses aggregation granularity: by province or by province+city.
func locationGroupID(provinceFilter string) interface{} {
	if provinceFilter != "" {
		return bson.M{"province": "$province", "city": "$city"}
	}
	return "$province"
}

func parseLocationGroupID(raw bson.Raw) (province, city string) {
	var provinceOnly string
	if err := bson.Unmarshal(raw, &provinceOnly); err == nil {
		return provinceOnly, ""
	}
	var loc struct {
		Province string `bson:"province"`
		City     string `bson:"city"`
	}
	if err := bson.Unmarshal(raw, &loc); err == nil {
		return loc.Province, loc.City
	}
	return "", ""
}

// GetLocationDetail returns users in a province/city and their assigned tasks (paginated).
func (r *MongoGeoRepository) GetLocationDetail(province, city string, page, limit int) (domain.GeoLocationDetail, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	userMatch := bson.M{"role": string(domain.RoleUser)}
	location.MergeMatch(userMatch, province, city)

	userCursor, err := r.users.Find(ctx, userMatch, options.Find().SetSort(bson.D{{Key: "full_name", Value: 1}}))
	if err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}
	defer userCursor.Close(ctx)

	var userDocs []locationUserDoc
	if err := userCursor.All(ctx, &userDocs); err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}

	users := make([]domain.User, len(userDocs))
	userIDs := make([]string, len(userDocs))
	var latSum, lngSum float64
	var coordCount int

	for i, doc := range userDocs {
		users[i] = userDocToDomain(&doc)
		userIDs[i] = doc.ID.Hex()
		if lat, lng, ok := coordsFromUserDoc(&doc); ok {
			latSum += lat
			lngSum += lng
			coordCount++
		}
	}

	var avgLat, avgLng float64
	if coordCount > 0 {
		avgLat = latSum / float64(coordCount)
		avgLng = lngSum / float64(coordCount)
	}

	summary := domain.ProvinceStats{
		Province: province,
		City:     city,
		Users:    int64(len(users)),
	}
	applyCoords(&summary, avgLat, avgLng)

	if len(userIDs) == 0 {
		return domain.GeoLocationDetail{
			Province:  province,
			City:      city,
			Latitude:  summary.Latitude,
			Longitude: summary.Longitude,
			Summary:   summary,
			Users:     users,
			Tasks:     nil,
		}, 0, nil
	}

	taskMatch := bson.M{"assigned_to": bson.M{"$in": userIDs}}

	total, err := r.tasks.CountDocuments(ctx, taskMatch)
	if err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}

	statusPipeline := mongo.Pipeline{
		{{Key: "$match", Value: taskMatch}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
	}
	statusCursor, err := r.tasks.Aggregate(ctx, statusPipeline)
	if err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}
	for statusCursor.Next(ctx) {
		var row struct {
			Status string `bson:"_id"`
			Count  int64  `bson:"count"`
		}
		if err := statusCursor.Decode(&row); err != nil {
			statusCursor.Close(ctx)
			return domain.GeoLocationDetail{}, 0, err
		}
		summary.Tasks += row.Count
		switch row.Status {
		case "DONE":
			summary.Done = row.Count
		case "IN_PROGRESS":
			summary.InProgress = row.Count
		case "TODO":
			summary.Todo = row.Count
		}
	}
	statusCursor.Close(ctx)

	params := pagination.Params{Page: page, Limit: limit}
	params.Normalize()
	taskOpts := options.Find().
		SetSkip(int64(params.Offset())).
		SetLimit(int64(params.Limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	taskCursor, err := r.tasks.Find(ctx, taskMatch, taskOpts)
	if err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}
	defer taskCursor.Close(ctx)

	var taskDocs []locationTaskDoc
	if err := taskCursor.All(ctx, &taskDocs); err != nil {
		return domain.GeoLocationDetail{}, 0, err
	}

	tasks := make([]domain.Task, len(taskDocs))
	for i := range taskDocs {
		tasks[i] = taskDocToDomain(&taskDocs[i])
	}

	return domain.GeoLocationDetail{
		Province:  province,
		City:      city,
		Latitude:  summary.Latitude,
		Longitude: summary.Longitude,
		Summary:   summary,
		Users:     users,
		Tasks:     tasks,
	}, total, nil
}

func userDocToDomain(doc *locationUserDoc) domain.User {
	return domain.User{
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

func taskDocToDomain(doc *locationTaskDoc) domain.Task {
	return domain.Task{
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

func coordsFromUserDoc(doc *locationUserDoc) (lat, lng float64, ok bool) {
	if len(doc.Location.Coordinates) < 2 {
		return 0, 0, false
	}
	lng = doc.Location.Coordinates[0]
	lat = doc.Location.Coordinates[1]
	if !validCoordinatePair(lat, lng) {
		return 0, 0, false
	}
	return lat, lng, true
}
