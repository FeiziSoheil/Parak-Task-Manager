package dto

import (
	taskdto "geo-task-manager/internal/task/dto"
	userdto "geo-task-manager/internal/user/dto"
)

type ProvinceStats struct {
	Province   string  `json:"province"`
	City       string  `json:"city,omitempty"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Users      int64   `json:"users"`
	Tasks      int64   `json:"tasks"`
	Done       int64   `json:"done"`
	InProgress int64   `json:"in_progress"`
	Todo       int64   `json:"todo"`
}

type GeoAnalyticsQuery struct {
	Province string   `form:"province"`
	City     string   `form:"city"`
	Lat      *float64 `form:"lat"`
	Lng      *float64 `form:"lng"`
	RadiusKm float64  `form:"radius_km"`
}

// LocationDetailQuery loads users and tasks for a single province and city.
type LocationDetailQuery struct {
	Province string `form:"province"`
	City     string `form:"city"`
	Page     int    `form:"page"`
	Limit    int    `form:"limit"`
}

// LocationDetailResponse is the drill-down payload for one location.
type LocationDetailResponse struct {
	Province  string                   `json:"province"`
	City      string                   `json:"city"`
	Latitude  float64                  `json:"latitude"`
	Longitude float64                  `json:"longitude"`
	Summary   ProvinceStats            `json:"summary"`
	Users     []userdto.UserResponse   `json:"users"`
	Tasks     []taskdto.TaskResponse   `json:"tasks"`
}
