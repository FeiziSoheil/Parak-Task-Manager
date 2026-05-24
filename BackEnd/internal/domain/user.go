package domain

import "time"

// User is the core user entity — no framework or persistence tags.
type User struct {
	ID           string
	FullName     string
	Email        string
	PasswordHash string
	Role         Role

	Province string
	City     string
	Location GeoLocation

	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserRepository defines persistence operations for users (implemented in infrastructure).
type UserRepository interface {
	Create(user *User) error
	GetByID(id string) (*User, error)
	GetByIDs(ids []string) (map[string]*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id string) error
	List(filter UserListFilter) ([]User, int64, error)
}

// UserListFilter holds query options for listing users.
type UserListFilter struct {
	Role     *Role
	Province string
	City     string
	Page     int
	Limit    int
}
