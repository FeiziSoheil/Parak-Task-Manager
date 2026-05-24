package domain

// Actor identifies the authenticated user performing an operation.
type Actor struct {
	UserID string
	Role   Role
}

func (a Actor) IsAdmin() bool {
	return a.Role.IsAdmin()
}

// RequireAdmin returns ErrForbidden when the actor is not an administrator.
func (a Actor) RequireAdmin() error {
	if !a.IsAdmin() {
		return ErrForbidden
	}
	return nil
}

// CanViewTask reports whether the actor may read a task and its related detail.
func (a Actor) CanViewTask(task *Task) bool {
	if task == nil {
		return false
	}
	return a.IsAdmin() || task.AssignedTo == a.UserID
}

// CanUpdateTaskStatus reports whether the actor may change a task's status.
func (a Actor) CanUpdateTaskStatus(task *Task) bool {
	return a.CanViewTask(task)
}

// CanViewProject reports whether the actor may read a project.
func (a Actor) CanViewProject(project *Project) bool {
	if project == nil {
		return false
	}
	return a.IsAdmin() || project.IsMember(a.UserID)
}
