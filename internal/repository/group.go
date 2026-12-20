package repository

import (
	"context"
	"errors"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type groupRepository struct {
	q *sqlc.Queries
}

func NewGroupRepository(db sqlc.DBTX) domain.GroupRepository {
	return &groupRepository{q: sqlc.New(db)}
}

func (r *groupRepository) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	rows, err := r.q.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, domain.ErrNotFound
	}

	group := &domain.Group{
		ID:       rows[0].ID,
		AdminIDs: make([]string, 0, len(rows)),
	}
	for _, row := range rows {
		if row.UserID.Valid {
			group.AdminIDs = append(group.AdminIDs, row.UserID.String)
		}
	}

	return group, nil
}

func (r *groupRepository) List(ctx context.Context) ([]*domain.Group, error) {
	rows, err := r.q.ListGroups(ctx)
	if err != nil {
		return nil, err
	}

	groups := make([]*domain.Group, 0)
	var current *domain.Group
	for _, row := range rows {
		if current == nil || current.ID != row.ID {
			current = &domain.Group{
				ID:       row.ID,
				AdminIDs: []string{},
			}
			groups = append(groups, current)
		}

		if row.UserID.Valid {
			current.AdminIDs = append(current.AdminIDs, row.UserID.String)
		}
	}

	return groups, nil
}

func (r *groupRepository) ListByAdminID(ctx context.Context, adminID string) ([]*domain.Group, error) {
	rows, err := r.q.ListGroupsByAdminID(ctx, adminID)
	if err != nil {
		return nil, err
	}

	groups := make([]*domain.Group, 0)
	var current *domain.Group
	for _, row := range rows {
		if current == nil || current.ID != row.ID {
			current = &domain.Group{
				ID:       row.ID,
				AdminIDs: []string{},
			}
			groups = append(groups, current)
		}

		if row.UserID.Valid {
			current.AdminIDs = append(current.AdminIDs, row.UserID.String)
		}
	}

	return groups, nil
}

func (r *groupRepository) Create(ctx context.Context, group *domain.Group) (*domain.Group, error) {
	err := r.q.CreateGroup(ctx, group.ID)
	if errors.Is(err, errDuplicateEntry) {
		return nil, domain.ErrGroupAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	for _, userID := range group.AdminIDs {
		if err := r.AddAdmin(ctx, group.ID, userID); err != nil {
			return nil, err
		}
	}

	return r.GetByID(ctx, group.ID)
}

func (r *groupRepository) AddAdmin(ctx context.Context, groupID, userID string) error {
	n, err := r.q.AddGroupAdmin(ctx, sqlc.AddGroupAdminParams{
		GroupID: groupID,
		UserID:  userID,
	})
	if errors.Is(err, errDuplicateEntry) {
		return domain.ErrGroupAdminAlreadyExists
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *groupRepository) RemoveAdmin(ctx context.Context, groupID, userID string) error {
	n, err := r.q.RemoveGroupAdmin(ctx, sqlc.RemoveGroupAdminParams{
		GroupID: groupID,
		UserID:  userID,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}
