package usecase

import (
	"context"
	"errors"

	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

type Authorizer interface {
	RequireOwner(ctx context.Context, owner domain.OwnerRef) error
}

type authorizer struct {
	groupRepo domain.GroupRepository
}

func NewAuthorizer(groupRepo domain.GroupRepository) Authorizer {
	return &authorizer{groupRepo: groupRepo}
}

func (a *authorizer) RequireOwner(ctx context.Context, owner domain.OwnerRef) error {
	actor, ok := auth.GetUserID(ctx)
	if !ok || actor == "" || owner.ID == "" {
		return domain.ErrForbidden
	}

	switch owner.Kind {
	case domain.OwnerUser:
		if owner.ID != actor {
			return domain.ErrForbidden
		}

	case domain.OwnerGroup:
		group, err := a.groupRepo.GetByID(ctx, owner.ID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrForbidden
		}
		if err != nil {
			return err
		}

		if !group.IsAdmin(actor) {
			return domain.ErrForbidden
		}

	default:
		return domain.ErrInvalidOwnerKind
	}

	return nil
}
