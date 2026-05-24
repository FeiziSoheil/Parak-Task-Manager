package mapper

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/project/dto"
)

func ToMemberSummary(u *domain.User) dto.ProjectMemberSummary {
	return dto.ProjectMemberSummary{
		ID:       u.ID,
		FullName: u.FullName,
		Email:    u.Email,
	}
}

func ToResponse(p *domain.Project, members []dto.ProjectMemberSummary) dto.ProjectResponse {
	return dto.ProjectResponse{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		CreatedBy:   p.CreatedBy,
		Members:     members,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func ToList(projects []domain.Project, membersByProject [][]dto.ProjectMemberSummary) []dto.ProjectResponse {
	out := make([]dto.ProjectResponse, len(projects))
	for i := range projects {
		members := membersByProject[i]
		if members == nil {
			members = []dto.ProjectMemberSummary{}
		}
		out[i] = ToResponse(&projects[i], members)
	}
	return out
}
