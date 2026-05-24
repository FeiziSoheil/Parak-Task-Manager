package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/search/dto"
	"geo-task-manager/internal/search/usecase"
)

type mockSearchRepo struct {
	tasks  []domain.Task
	total  int64
	filter domain.TaskSearchFilter
}

func (m *mockSearchRepo) SearchTasks(filter domain.TaskSearchFilter) ([]domain.Task, int64, error) {
	m.filter = filter
	return m.tasks, m.total, nil
}

func TestSearchReturnsDomainTasks(t *testing.T) {
	repo := &mockSearchRepo{
		tasks: []domain.Task{{ID: "task-1", Title: "Found", AssignedTo: "user-1"}},
		total: 1,
	}
	uc := usecase.New(repo)

	tasks, meta, err := uc.Search(
		domain.Actor{UserID: "user-1", Role: domain.RoleUser},
		dto.SearchTasksQuery{Page: 1, Limit: 20},
	)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	assert.Equal(t, "task-1", tasks[0].ID)
	assert.Equal(t, int64(1), meta.Total)
	assert.Equal(t, "user-1", repo.filter.AssignedTo)
}

func TestSearchScopesNonAdminToOwnTasks(t *testing.T) {
	repo := &mockSearchRepo{}
	uc := usecase.New(repo)

	_, _, err := uc.Search(
		domain.Actor{UserID: "user-2", Role: domain.RoleUser},
		dto.SearchTasksQuery{Q: "report"},
	)
	require.NoError(t, err)
	assert.Equal(t, "user-2", repo.filter.AssignedTo)
	assert.Equal(t, "report", repo.filter.Query)
}
