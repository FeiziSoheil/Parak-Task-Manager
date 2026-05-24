package mapper

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/task/dto"
)

func ToResponse(t *domain.Task) dto.TaskResponse {
	return dto.TaskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		ProjectID:   t.ProjectID,
		AssignedTo:  t.AssignedTo,
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		DueDate:     t.DueDate,
		CreatedBy:   t.CreatedBy,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func ToList(tasks []domain.Task) []dto.TaskResponse {
	out := make([]dto.TaskResponse, len(tasks))
	for i := range tasks {
		out[i] = ToResponse(&tasks[i])
	}
	return out
}

func ToUserSummary(u *domain.User) dto.TaskUserSummary {
	return dto.TaskUserSummary{
		ID:       u.ID,
		FullName: u.FullName,
		Email:    u.Email,
		Role:     string(u.Role),
		Province: u.Province,
		City:     u.City,
	}
}

func ToProjectSummary(p *domain.Project) dto.TaskProjectSummary {
	return dto.TaskProjectSummary{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		MemberCount: len(p.Members),
	}
}

func ToStatusCounts(counts map[domain.TaskStatus]int64) dto.TaskStatusCounts {
	todo := counts[domain.TaskStatusTodo]
	inProgress := counts[domain.TaskStatusInProgress]
	done := counts[domain.TaskStatusDone]
	return dto.TaskStatusCounts{
		Todo:       todo,
		InProgress: inProgress,
		Done:       done,
		Total:      todo + inProgress + done,
	}
}

func ToDetailResponse(
	task *domain.Task,
	project *domain.Project,
	assignee, creator *domain.User,
	stats map[domain.TaskStatus]int64,
) dto.TaskDetailResponse {
	return dto.TaskDetailResponse{
		ID:               task.ID,
		Title:            task.Title,
		Description:      task.Description,
		ProjectID:        task.ProjectID,
		AssignedTo:       task.AssignedTo,
		Status:           string(task.Status),
		Priority:         string(task.Priority),
		DueDate:          task.DueDate,
		CreatedBy:        task.CreatedBy,
		CreatedAt:        task.CreatedAt,
		UpdatedAt:        task.UpdatedAt,
		Project:          ToProjectSummary(project),
		Assignee:         ToUserSummary(assignee),
		Creator:          ToUserSummary(creator),
		ProjectTaskStats: ToStatusCounts(stats),
	}
}
