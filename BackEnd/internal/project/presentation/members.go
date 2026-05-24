package presentation

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/project/dto"
	"geo-task-manager/internal/project/mapper"
)

// MemberResolver loads project member summaries for API responses.
type MemberResolver struct {
	users domain.UserRepository
}

func NewMemberResolver(users domain.UserRepository) *MemberResolver {
	return &MemberResolver{users: users}
}

func (r *MemberResolver) ForProject(memberIDs []string) []dto.ProjectMemberSummary {
	return r.summaries(memberIDs, r.loadUsers(memberIDs))
}

func (r *MemberResolver) ForProjects(projects []domain.Project) [][]dto.ProjectMemberSummary {
	unique := make(map[string]struct{})
	for _, p := range projects {
		for _, id := range p.Members {
			unique[id] = struct{}{}
		}
	}
	ids := make([]string, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	users := r.loadUsers(ids)

	out := make([][]dto.ProjectMemberSummary, len(projects))
	for i, p := range projects {
		out[i] = r.summaries(p.Members, users)
	}
	return out
}

func (r *MemberResolver) loadUsers(ids []string) map[string]*domain.User {
	if len(ids) == 0 {
		return nil
	}
	users, err := r.users.GetByIDs(ids)
	if err != nil {
		return nil
	}
	return users
}

func (r *MemberResolver) summaries(memberIDs []string, users map[string]*domain.User) []dto.ProjectMemberSummary {
	out := make([]dto.ProjectMemberSummary, 0, len(memberIDs))
	for _, id := range memberIDs {
		if u, ok := users[id]; ok && u != nil {
			out = append(out, mapper.ToMemberSummary(u))
			continue
		}
		out = append(out, dto.ProjectMemberSummary{ID: id})
	}
	return out
}
