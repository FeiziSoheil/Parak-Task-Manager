package dto

import "time"

type LocationResponse struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

type UserResponse struct {
	ID        string           `json:"id"`
	FullName  string           `json:"full_name"`
	Email     string           `json:"email"`
	Role      string           `json:"role"`
	Province  string           `json:"province"`
	City      string           `json:"city"`
	Location  LocationResponse `json:"location"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type CreateUserRequest struct {
	FullName  string  `json:"full_name" validate:"required,min=2,max=100"`
	Email     string  `json:"email" validate:"required,email"`
	Password  string  `json:"password" validate:"required,min=8"`
	Role      string  `json:"role" validate:"required,oneof=ADMIN USER"`
	Province  string  `json:"province" validate:"required"`
	City      string  `json:"city" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Latitude  float64 `json:"latitude" validate:"required"`
}

type UpdateUserRequest struct {
	FullName  *string  `json:"full_name" validate:"omitempty,min=2,max=100"`
	Province  *string  `json:"province"`
	City      *string  `json:"city"`
	Longitude *float64 `json:"longitude"`
	Latitude  *float64 `json:"latitude"`
	Password  *string  `json:"password" validate:"omitempty,min=8"`
}

type ListUsersQuery struct {
	Role     string `form:"role"`
	Province string `form:"province"`
	City     string `form:"city"`
	Page     int    `form:"page"`
	Limit    int    `form:"limit"`
}
