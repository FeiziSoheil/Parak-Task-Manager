package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/task/dto"
	"geo-task-manager/internal/task/usecase"
)

type mockTaskRepo struct {
	tasks map[string]*domain.Task
}

func (m *mockTaskRepo) Create(t *domain.Task) error {
	if m.tasks == nil {
		m.tasks = map[string]*domain.Task{}
	}
	t.ID = "task-1"
	m.tasks[t.ID] = t
	return nil
}
func (m *mockTaskRepo) GetByID(id string) (*domain.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}
func (m *mockTaskRepo) Update(t *domain.Task) error {
	m.tasks[t.ID] = t
	return nil
}
func (m *mockTaskRepo) Delete(id string) error { return nil }
func (m *mockTaskRepo) List(filter domain.TaskListFilter) ([]domain.Task, int64, error) {
	return nil, 0, nil
}
func (m *mockTaskRepo) CountByStatus(projectID string) (map[domain.TaskStatus]int64, error) {
	return map[domain.TaskStatus]int64{
		domain.TaskStatusTodo:       1,
		domain.TaskStatusInProgress: 0,
		domain.TaskStatusDone:       0,
	}, nil
}

type mockProjectRepo struct {
	project *domain.Project
}

func (m *mockProjectRepo) Create(p *domain.Project) error { return nil }
func (m *mockProjectRepo) GetByID(id string) (*domain.Project, error) { return m.project, nil }
func (m *mockProjectRepo) Update(p *domain.Project) error { return nil }
func (m *mockProjectRepo) Delete(id string) error { return nil }
func (m *mockProjectRepo) List(filter domain.ProjectListFilter) ([]domain.Project, int64, error) {
	return nil, 0, nil
}
func (m *mockProjectRepo) AddMember(projectID, userID string) error {
	if m.project != nil && projectID == m.project.ID {
		if !m.project.IsMember(userID) {
			m.project.Members = append(m.project.Members, userID)
		}
	}
	return nil
}
func (m *mockProjectRepo) RemoveMember(projectID, userID string) error { return nil }
func (m *mockProjectRepo) IsMember(projectID, userID string) (bool, error) { return true, nil }

type mockUserRepo struct{}

func (m *mockUserRepo) Create(user *domain.User) error { return nil }
func (m *mockUserRepo) GetByID(id string) (*domain.User, error) {
	return &domain.User{
		ID:       id,
		FullName: "User " + id,
		Email:    id + "@example.com",
		Role:     domain.RoleUser,
		Province: "Tehran",
		City:     "Tehran",
	}, nil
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
func (m *mockUserRepo) Update(user *domain.User) error { return nil }
func (m *mockUserRepo) Delete(id string) error { return nil }
func (m *mockUserRepo) List(filter domain.UserListFilter) ([]domain.User, int64, error) {
	return nil, 0, nil
}

type mockSearchRepo struct{}

func (m *mockSearchRepo) SearchTasks(filter domain.TaskSearchFilter) ([]domain.Task, int64, error) {
	return nil, 0, nil
}

func newTaskUsecase(taskRepo *mockTaskRepo, projectRepo *mockProjectRepo) *usecase.Usecase {
	return usecase.New(taskRepo, &mockSearchRepo{}, projectRepo, &mockUserRepo{})
}

func TestCreateTaskAddsAssigneeToProjectWhenNotMember(t *testing.T) {
	projectRepo := &mockProjectRepo{project: &domain.Project{ID: "proj-1", Members: []string{}}}
	taskRepo := &mockTaskRepo{}
	uc := newTaskUsecase(taskRepo, projectRepo)
	admin := domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}

	task, err := uc.Create(admin, "admin-1", dto.CreateTaskRequest{
		Title:      "New task",
		ProjectID:  "proj-1",
		AssignedTo: "user-1",
		Priority:   "LOW",
	})
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.True(t, projectRepo.project.IsMember("user-1"))
	assert.Equal(t, "user-1", task.AssignedTo)
}

func TestUserCanUpdateOwnTaskStatus(t *testing.T) {
	taskRepo := &mockTaskRepo{tasks: map[string]*domain.Task{
		"task-1": {
			ID: "task-1", AssignedTo: "user-1",
			Status: domain.TaskStatusTodo, ProjectID: "proj-1",
		},
	}}
	projectRepo := &mockProjectRepo{project: &domain.Project{ID: "proj-1", Members: []string{"user-1"}}}
	uc := newTaskUsecase(taskRepo, projectRepo)

	updated, err := uc.UpdateStatus(domain.Actor{UserID: "user-1", Role: domain.RoleUser}, "task-1", dto.UpdateStatusRequest{Status: "DONE"})
	require.NoError(t, err)
	assert.Equal(t, domain.TaskStatusDone, updated.Status)
}

func TestUserCannotUpdateOthersTask(t *testing.T) {
	taskRepo := &mockTaskRepo{tasks: map[string]*domain.Task{
		"task-1": {ID: "task-1", AssignedTo: "other-user", Status: domain.TaskStatusTodo},
	}}
	uc := newTaskUsecase(taskRepo, &mockProjectRepo{})

	_, err := uc.UpdateStatus(domain.Actor{UserID: "user-1", Role: domain.RoleUser}, "task-1", dto.UpdateStatusRequest{Status: "DONE"})
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestGetDetailAggregatesRelatedEntities(t *testing.T) {
	taskRepo := &mockTaskRepo{tasks: map[string]*domain.Task{
		"task-1": {
			ID: "task-1", Title: "Detail task", Description: "Desc",
			ProjectID: "proj-1", AssignedTo: "user-1", CreatedBy: "admin-1",
			Status: domain.TaskStatusTodo, Priority: domain.TaskPriorityHigh,
		},
	}}
	projectRepo := &mockProjectRepo{
		project: &domain.Project{
			ID: "proj-1", Title: "Project A", Description: "Project desc",
			Members: []string{"user-1"},
		},
	}
	uc := newTaskUsecase(taskRepo, projectRepo)

	actor := domain.Actor{UserID: "user-1", Role: domain.RoleUser}
	detail, err := uc.GetDetail(actor, "task-1")
	require.NoError(t, err)
	require.NotNil(t, detail)
	assert.Equal(t, "Detail task", detail.Task.Title)
	assert.Equal(t, "Project A", detail.Project.Title)
	assert.Equal(t, "user-1", detail.Assignee.ID)
	assert.Equal(t, "admin-1", detail.Creator.ID)
	assert.NotNil(t, detail.ProjectTaskStats)
}

func TestGetDetailForbiddenForNonAssignee(t *testing.T) {
	taskRepo := &mockTaskRepo{tasks: map[string]*domain.Task{
		"task-1": {ID: "task-1", AssignedTo: "other-user", ProjectID: "proj-1"},
	}}
	uc := newTaskUsecase(taskRepo, &mockProjectRepo{})

	_, err := uc.GetDetail(domain.Actor{UserID: "user-1", Role: domain.RoleUser}, "task-1")
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestGetDetailAllowedForAdmin(t *testing.T) {
	taskRepo := &mockTaskRepo{tasks: map[string]*domain.Task{
		"task-1": {
			ID: "task-1", AssignedTo: "other-user", ProjectID: "proj-1",
			CreatedBy: "admin-1", Status: domain.TaskStatusTodo,
		},
	}}
	projectRepo := &mockProjectRepo{project: &domain.Project{ID: "proj-1", Title: "P"}}
	uc := newTaskUsecase(taskRepo, projectRepo)

	detail, err := uc.GetDetail(domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}, "task-1")
	require.NoError(t, err)
	assert.Equal(t, "other-user", detail.Task.AssignedTo)
}
