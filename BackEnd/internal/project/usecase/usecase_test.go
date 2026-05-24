package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/project/usecase"
)

type mockProjectRepo struct {
	projects map[string]*domain.Project
}

func (m *mockProjectRepo) Create(p *domain.Project) error { return nil }
func (m *mockProjectRepo) GetByID(id string) (*domain.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p, nil
}
func (m *mockProjectRepo) Update(p *domain.Project) error { return nil }
func (m *mockProjectRepo) Delete(id string) error          { return nil }
func (m *mockProjectRepo) List(filter domain.ProjectListFilter) ([]domain.Project, int64, error) {
	return nil, 0, nil
}
func (m *mockProjectRepo) AddMember(projectID, userID string) error    { return nil }
func (m *mockProjectRepo) RemoveMember(projectID, userID string) error { return nil }
func (m *mockProjectRepo) IsMember(projectID, userID string) (bool, error) {
	p, err := m.GetByID(projectID)
	if err != nil {
		return false, err
	}
	return p.IsMember(userID), nil
}

type mockUserRepo struct{}

func (m *mockUserRepo) Create(user *domain.User) error { return nil }
func (m *mockUserRepo) GetByID(id string) (*domain.User, error) {
	return &domain.User{ID: id}, nil
}
func (m *mockUserRepo) GetByIDs(ids []string) (map[string]*domain.User, error) {
	out := make(map[string]*domain.User, len(ids))
	for _, id := range ids {
		u, _ := m.GetByID(id)
		out[id] = u
	}
	return out, nil
}
func (m *mockUserRepo) GetByEmail(email string) (*domain.User, error) { return nil, nil }
func (m *mockUserRepo) Update(user *domain.User) error                { return nil }
func (m *mockUserRepo) Delete(id string) error                        { return nil }
func (m *mockUserRepo) List(filter domain.UserListFilter) ([]domain.User, int64, error) {
	return nil, 0, nil
}

func TestGetByIDForbiddenForNonMember(t *testing.T) {
	repo := &mockProjectRepo{projects: map[string]*domain.Project{
		"proj-1": {ID: "proj-1", Members: []string{"member-1"}},
	}}
	uc := usecase.New(repo, &mockUserRepo{})

	_, err := uc.GetByID(domain.Actor{UserID: "outsider", Role: domain.RoleUser}, "proj-1")
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestGetByIDAllowedForMember(t *testing.T) {
	repo := &mockProjectRepo{projects: map[string]*domain.Project{
		"proj-1": {ID: "proj-1", Title: "Alpha", Members: []string{"member-1"}},
	}}
	uc := usecase.New(repo, &mockUserRepo{})

	project, err := uc.GetByID(domain.Actor{UserID: "member-1", Role: domain.RoleUser}, "proj-1")
	require.NoError(t, err)
	assert.Equal(t, "Alpha", project.Title)
}
