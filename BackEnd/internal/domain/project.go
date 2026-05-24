package domain

import "time"

// Project represents a collaborative workspace.
type Project struct {
	ID          string
	Title       string
	Description string
	CreatedBy   string
	Members     []string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProjectRepository defines persistence operations for projects.
type ProjectRepository interface {
	Create(project *Project) error
	GetByID(id string) (*Project, error)
	Update(project *Project) error
	Delete(id string) error
	List(filter ProjectListFilter) ([]Project, int64, error)
	AddMember(projectID, userID string) error
	RemoveMember(projectID, userID string) error
	IsMember(projectID, userID string) (bool, error)
}

// ProjectListFilter holds query options for listing projects.
type ProjectListFilter struct {
	CreatedBy string
	MemberID  string
	Page      int
	Limit     int
}

// IsMember checks membership in-memory (e.g. after load).
func (p *Project) IsMember(userID string) bool {
	for _, m := range p.Members {
		if m == userID {
			return true
		}
	}
	return false
}
