package usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"geo-task-manager/internal/auth/dto"
	"geo-task-manager/internal/auth/usecase"
	"geo-task-manager/internal/domain"
	"geo-task-manager/pkg/config"
	"geo-task-manager/pkg/token"
)

type mockUserRepo struct {
	byEmail map[string]*domain.User
}

func (m *mockUserRepo) Create(user *domain.User) error { return nil }
func (m *mockUserRepo) GetByID(id string) (*domain.User, error) { return nil, domain.ErrNotFound }
func (m *mockUserRepo) GetByIDs(ids []string) (map[string]*domain.User, error) {
	return map[string]*domain.User{}, nil
}
func (m *mockUserRepo) GetByEmail(email string) (*domain.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}
func (m *mockUserRepo) Update(user *domain.User) error { return nil }
func (m *mockUserRepo) Delete(id string) error { return nil }
func (m *mockUserRepo) List(filter domain.UserListFilter) ([]domain.User, int64, error) {
	return nil, 0, nil
}

func TestLoginSuccess(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	repo := &mockUserRepo{byEmail: map[string]*domain.User{
		"admin@test.com": {
			ID: "1", Email: "admin@test.com",
			PasswordHash: string(hash), Role: domain.RoleAdmin,
		},
	}}
	tokenSvc := token.NewService(config.JWTConfig{Secret: "test-secret-key-min-32-characters", Expiry: time.Hour})
	uc := usecase.New(repo, tokenSvc)

	tok, err := uc.Login(dto.LoginRequest{Email: "admin@test.com", Password: "secret123"})
	require.NoError(t, err)
	assert.NotEmpty(t, tok)

	claims, err := tokenSvc.Parse(tok)
	require.NoError(t, err)
	assert.Equal(t, "1", claims.UserID)
	assert.Equal(t, domain.RoleAdmin, claims.Role)
}

func TestLoginInvalidPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	repo := &mockUserRepo{byEmail: map[string]*domain.User{
		"admin@test.com": {ID: "1", Email: "admin@test.com", PasswordHash: string(hash)},
	}}
	uc := usecase.New(repo, token.NewService(config.JWTConfig{Secret: "test-secret-key-min-32-characters", Expiry: time.Hour}))

	_, err := uc.Login(dto.LoginRequest{Email: "admin@test.com", Password: "wrong"})
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}
