package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry012/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, projectID string, filter SearchFilter) ([]domain.Task, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, projectID, actorID)
	tasks, err := s.repo.ListTasks(ctx, projectID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Task, 0, len(tasks))
	for _, task := range tasks {
		if !domain.CanViewTask(actor, task, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(task.Title+" "+task.Body), query) {
			continue
		}
		if filter.AuthorID != "" && task.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && task.Status != filter.Status {
			continue
		}
		if filter.From != nil && task.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && task.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(task.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, task)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Task{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, projectID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, projectID, actorID)
	items, err := s.repo.ListActivities(ctx, projectID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.TaskID == "" {
			visible = append(visible, item)
			continue
		}
		task, err := s.repo.TaskByID(ctx, item.TaskID)
		if err == nil && domain.CanViewTask(actor, task, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) ProjectStats(ctx context.Context, actorID, projectID string, now time.Time) (domain.Stats, error) {
	tasks, err := s.Search(ctx, actorID, projectID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleTasks: len(tasks)}
	for _, task := range tasks {
		if task.Status == domain.TaskPublished {
			stats.Published++
		}
		if task.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[task.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, task.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
