package application

import (
	"context"
	"time"

	"github.com/wyw14/cry012/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, domain.User) error
	UpdateUser(context.Context, domain.User) error
	UserByID(context.Context, string) (domain.User, error)
	UserByEmail(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.User, error)

	CreateProject(context.Context, domain.Project) error
	UpdateProject(context.Context, domain.Project) error
	ProjectByID(context.Context, string) (domain.Project, error)
	ListProjects(context.Context) ([]domain.Project, error)
	UpsertMembership(context.Context, domain.Membership) error
	Membership(context.Context, string, string) (domain.Membership, error)
	ListMemberships(context.Context, string) ([]domain.Membership, error)
	TransferOwnership(context.Context, string, string, string) error

	CreateInvitation(context.Context, domain.Invitation) error
	InvitationByID(context.Context, string) (domain.Invitation, error)
	UpdateInvitation(context.Context, domain.Invitation) error
	ListInvitations(context.Context, string) ([]domain.Invitation, error)

	CreateTask(context.Context, domain.Task) error
	UpdateTask(context.Context, domain.Task) error
	TaskByID(context.Context, string) (domain.Task, error)
	ListTasks(context.Context, string) ([]domain.Task, error)
	CreateComment(context.Context, domain.Comment) error
	ListComments(context.Context, string) ([]domain.Comment, error)

	AppendActivity(context.Context, domain.Activity) error
	ListActivities(context.Context, string) ([]domain.Activity, error)
	AppendAudit(context.Context, domain.AuditEvent) error
	ListAudits(context.Context) ([]domain.AuditEvent, error)

	StoreRefreshToken(context.Context, domain.RefreshToken) error
	RefreshToken(context.Context, string) (domain.RefreshToken, error)
	UpdateRefreshToken(context.Context, domain.RefreshToken) error
	ConsumeRefreshToken(context.Context, string, time.Time) (domain.RefreshToken, error)
	RevokeTokenFamily(context.Context, string, time.Time) error

	DoIdempotent(context.Context, string, func() (string, error)) (string, error)
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() string
}

type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) error
}

type TokenManager interface {
	IssueAccess(user domain.User) (string, error)
	ParseAccess(string) (string, error)
	NewRefreshToken() (plain, hash, familyID string, err error)
	HashRefresh(string) string
}

type RequestMeta struct {
	RequestID string
}

type SearchFilter struct {
	Query    string
	Tags     []string
	AuthorID string
	Status   domain.TaskStatus
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
	Sort     string
}
