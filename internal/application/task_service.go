package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry012/internal/domain"
)

type TaskService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateTaskInput struct {
	ProjectID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.TaskVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewTaskService(repo Repository, clock Clock, ids IDGenerator) *TaskService {
	return &TaskService{repo: repo, clock: clock, ids: ids}
}

func (s *TaskService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateTaskInput, meta RequestMeta) (domain.Task, error) {
	member, err := s.repo.Membership(ctx, in.ProjectID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Task{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.ProjectID, actorID, "task.create", idempotencyKey)
	taskID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		task := domain.Task{ID: s.ids.New(), ProjectID: in.ProjectID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.TaskDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateTask(ctx, task); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ProjectID: in.ProjectID, ActorID: actorID, TaskID: task.ID, Kind: "task.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: in.ProjectID, Action: "task.create", TargetType: "task", TargetID: task.ID, RequestID: meta.RequestID, CreatedAt: now})
		return task.ID, nil
	})
	if err != nil {
		return domain.Task{}, err
	}
	return s.repo.TaskByID(ctx, taskID)
}

func (s *TaskService) Transition(ctx context.Context, actorID, taskID string, to domain.TaskStatus, meta RequestMeta) (domain.Task, error) {
	task, err := s.repo.TaskByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Task{}, err
	}
	member, _ := s.repo.Membership(ctx, task.ProjectID, actorID)
	if !domain.CanEditTask(actor, task, &member) || !task.CanTransition(to) {
		return domain.Task{}, domain.ErrForbidden
	}
	task.Status = to
	task.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateTask(ctx, task); err != nil {
		return domain.Task{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ProjectID: task.ProjectID, ActorID: actorID, TaskID: task.ID, Kind: "task." + string(to), CreatedAt: task.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: task.ProjectID, Action: "task.transition", TargetType: "task", TargetID: task.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: task.UpdatedAt})
	return task, nil
}
