package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry012/internal/domain"
)

type ProjectService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewProjectService(repo Repository, clock Clock, ids IDGenerator) *ProjectService {
	return &ProjectService{repo: repo, clock: clock, ids: ids}
}

func (s *ProjectService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Project, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Project{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Project{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateProject(ctx, ws); err != nil {
		return domain.Project{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{ProjectID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Project{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: ws.ID, Action: "project.create", TargetType: "project", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *ProjectService) Invite(ctx context.Context, actorID, projectID, email string, role domain.ProjectRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, projectID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageProject(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), ProjectID: projectID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: projectID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *ProjectService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{ProjectID: invite.ProjectID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *ProjectService) TransferOwnership(ctx context.Context, actorID, projectID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, projectID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	project, err := s.repo.ProjectByID(ctx, projectID)
	if err != nil {
		return err
	}
	project.OwnerID = targetID
	project.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateProject(ctx, project); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ProjectID: projectID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
