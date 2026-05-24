package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"geo-task-manager/internal/domain"
)

func TestActorCanViewTask(t *testing.T) {
	t.Parallel()

	task := &domain.Task{AssignedTo: "user-1"}

	assert.True(t, domain.Actor{UserID: "user-1", Role: domain.RoleUser}.CanViewTask(task))
	assert.True(t, domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}.CanViewTask(task))
	assert.False(t, domain.Actor{UserID: "user-2", Role: domain.RoleUser}.CanViewTask(task))
}

func TestActorRequireAdmin(t *testing.T) {
	t.Parallel()

	assert.NoError(t, domain.Actor{Role: domain.RoleAdmin}.RequireAdmin())
	assert.ErrorIs(t, domain.Actor{Role: domain.RoleUser}.RequireAdmin(), domain.ErrForbidden)
}

func TestActorCanViewProject(t *testing.T) {
	t.Parallel()

	project := &domain.Project{Members: []string{"user-1"}}

	assert.True(t, domain.Actor{UserID: "user-1", Role: domain.RoleUser}.CanViewProject(project))
	assert.True(t, domain.Actor{UserID: "admin-1", Role: domain.RoleAdmin}.CanViewProject(project))
	assert.False(t, domain.Actor{UserID: "user-2", Role: domain.RoleUser}.CanViewProject(project))
}
