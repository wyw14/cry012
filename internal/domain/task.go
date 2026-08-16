package domain

import "time"

type TaskVisibility string

const (
	VisibilityPublic    TaskVisibility = "public"
	VisibilityProject TaskVisibility = "project"
	VisibilityPrivate   TaskVisibility = "private"
)

type TaskStatus string

const (
	TaskDraft     TaskStatus = "draft"
	TaskPublished TaskStatus = "published"
	TaskArchived  TaskStatus = "archived"
)

type Task struct {
	ID          string         `json:"id"`
	ProjectID string         `json:"project_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  TaskVisibility `json:"visibility"`
	Status      TaskStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Task) CanTransition(to TaskStatus) bool {
	switch c.Status {
	case TaskDraft:
		return to == TaskPublished || to == TaskArchived
	case TaskPublished:
		return to == TaskArchived || to == TaskDraft
	case TaskArchived:
		return to == TaskDraft
	default:
		return false
	}
}

func CanViewTask(actor User, task Task, member *Membership) bool {
	if actor.Status != UserActive || task.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if task.CreatorID == actor.ID || task.AssigneeID == actor.ID {
		return true
	}
	switch task.Visibility {
	case VisibilityPublic:
		return task.Status == TaskPublished
	case VisibilityProject:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditTask(actor User, task Task, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == task.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
