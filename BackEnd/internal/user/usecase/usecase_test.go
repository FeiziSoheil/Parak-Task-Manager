package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/user/dto"
	"geo-task-manager/internal/user/usecase"
)

type mockUserRepo struct {
	users map[string]*domain.User
}

func (m *mockUserRepo) Create(user *domain.User) error {
	if m.users == nil {
		m.users = map[string]*domain.User{}
	}
	for _, u := range m.users {
		if u.Email == user.Email {
			return domain.ErrAlreadyExists
		}
	}
	user.ID = "user-1"
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) GetByIDs(ids []string) (map[string]*domain.User, error) {
	out := make(map[string]*domain.User, len(ids))
	for _, id := range ids {
		if u, err := m.GetByID(id); err == nil {
			out[id] = u
		}
	}
	return out, nil
}

func (m *mockUserRepo) GetByID(id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockUserRepo) Update(user *domain.User) error {
	if _, ok := m.users[user.ID]; !ok {
		return domain.ErrNotFound
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) Delete(id string) error {
	if _, ok := m.users[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserRepo) List(filter domain.UserListFilter) ([]domain.User, int64, error) {
	out := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, int64(len(out)), nil
}

var adminActor = domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}

func TestCreateUser(t *testing.T) {
	uc := usecase.New(&mockUserRepo{})
	user, err := uc.Create(adminActor, dto.CreateUserRequest{
		FullName:  "Ali Test",
		Email:     "ali@test.com",
		Password:  "password123",
		Role:      "USER",
		Province:  "Tehran",
		City:      "Tehran",
		Longitude: 51.389,
		Latitude:  35.689,
	})
	require.NoError(t, err)
	assert.Equal(t, "ali@test.com", user.Email)
	assert.Equal(t, "Tehran", user.City)
	assert.Equal(t, domain.RoleUser, user.Role)
	assert.NotEmpty(t, user.PasswordHash)
}

func TestCreateUserInvalidRole(t *testing.T) {
	uc := usecase.New(&mockUserRepo{})
	_, err := uc.Create(adminActor, dto.CreateUserRequest{
		FullName:  "Bad",
		Email:     "bad@test.com",
		Password:  "password123",
		Role:      "SUPERADMIN",
		Province:  "Tehran",
		City:      "Tehran",
		Longitude: 51.389,
		Latitude:  35.689,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidRole)
}
