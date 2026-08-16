package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry012/internal/domain"
)

func (s *Store) CreateProject(ctx context.Context, ws domain.Project) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.projects[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.projects[ws.ID] = ws
	return nil
}

func (s *Store) UpdateProject(ctx context.Context, ws domain.Project) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.projects[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.projects[ws.ID] = ws
	return nil
}

func (s *Store) ProjectByID(ctx context.Context, id string) (domain.Project, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Project{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.projects[id]
	if !ok {
		return domain.Project{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListProjects(ctx context.Context) ([]domain.Project, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Project, 0, len(s.projects))
	for _, ws := range s.projects {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.ProjectID] == nil {
		s.members[member.ProjectID] = map[string]domain.Membership{}
	}
	s.members[member.ProjectID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, projectID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[projectID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, projectID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[projectID]))
	for _, member := range s.members[projectID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, projectID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.projects[projectID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[projectID][fromID]
	to, toOK := s.members[projectID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.projects[projectID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[projectID][fromID] = from
	s.members[projectID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, projectID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.ProjectID == projectID {
			items = append(items, invite)
		}
	}
	return items, nil
}
