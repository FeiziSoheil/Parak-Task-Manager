package mapper

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/user/dto"
)

func ToUserResponse(u *domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        u.ID,
		FullName:  u.FullName,
		Email:     u.Email,
		Role:      string(u.Role),
		Province:  u.Province,
		City:      u.City,
		Location:  dto.LocationResponse{Type: u.Location.Type, Coordinates: u.Location.Coordinates},
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func ToUserListResponse(users []domain.User) []dto.UserResponse {
	out := make([]dto.UserResponse, len(users))
	for i := range users {
		out[i] = ToUserResponse(&users[i])
	}
	return out
}
