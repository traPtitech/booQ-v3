package usecase

import (
	"context"

	"github.com/traPtitech/booQ-v3/internal/domain"
)

type OwnershipRepositories struct {
	Item        domain.ItemRepository
	Ownership   domain.TxOwnershipRepository
	Transaction domain.TransactionRepository
	Request     domain.RequestRepository
}

type OwnershipUseCase interface {
	ListOwnership(ctx context.Context, itemID int) ([]*domain.Ownership, error)
	CreateOwnership(ctx context.Context, ownership domain.Ownership) (*domain.Ownership, error)
	UpdateOwnership(ctx context.Context, key domain.OwnershipKey, ownership domain.Ownership) (*domain.Ownership, error)
	DeleteOwnership(ctx context.Context, key domain.OwnershipKey) error
}

type ownershipUseCase struct {
	ownershipRepo domain.OwnershipRepository
	txManager     domain.TxManager[OwnershipRepositories]
	authorizer    Authorizer
}

func NewOwnershipUseCase(
	ownershipRepo domain.OwnershipRepository,
	txManager domain.TxManager[OwnershipRepositories],
	authorizer Authorizer,
) OwnershipUseCase {
	return &ownershipUseCase{
		ownershipRepo: ownershipRepo,
		txManager:     txManager,
		authorizer:    authorizer,
	}
}

func (u *ownershipUseCase) ListOwnership(ctx context.Context, itemID int) ([]*domain.Ownership, error) {
	if itemID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	return u.ownershipRepo.ListByItemID(ctx, itemID)
}

func (u *ownershipUseCase) CreateOwnership(ctx context.Context, ownership domain.Ownership) (*domain.Ownership, error) {
	if ownership.Key.ItemID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	if err := u.authorizer.RequireOwner(ctx, ownership.Key.Owner()); err != nil {
		return nil, err
	}

	var created *domain.Ownership
	err := u.txManager.WithinTx(ctx, func(repos OwnershipRepositories) error {
		if _, err := repos.Item.GetByID(ctx, ownership.Key.ItemID); err != nil {
			return err
		}

		if err := ownership.Validate(); err != nil {
			return err
		}

		var err error
		created, err = repos.Ownership.Create(ctx, &ownership)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (u *ownershipUseCase) UpdateOwnership(ctx context.Context, key domain.OwnershipKey, ownership domain.Ownership) (*domain.Ownership, error) {
	if err := u.authorizer.RequireOwner(ctx, key.Owner()); err != nil {
		return nil, err
	}

	var updated *domain.Ownership

	err := u.txManager.WithinTx(ctx, func(repos OwnershipRepositories) error {
		current, err := repos.Ownership.GetForUpdate(ctx, key)
		if err != nil {
			return err
		}

		if ownership.Key.ItemID != key.ItemID {
			return domain.ErrInvalidItemID
		}

		if ownership.Key.Owner() != key.Owner() {
			return domain.ErrOwnerChangeNotAllowed
		}

		if ownership.Policy != current.Policy {
			pending, err := repos.Request.HasPending(ctx, key)
			if err != nil {
				return err
			}
			if pending {
				return domain.ErrOwnershipInUse
			}
		}

		borrowed, err := repos.Transaction.SumBorrowedQuantity(ctx, key)
		if err != nil {
			return err
		}

		next, err := current.ChangeSettings(ownership.Quantity, ownership.Policy, ownership.Memo, borrowed)
		if err != nil {
			return err
		}

		if err := repos.Ownership.Save(ctx, &next); err != nil {
			return err
		}

		updated = &next
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (u *ownershipUseCase) DeleteOwnership(ctx context.Context, key domain.OwnershipKey) error {
	if err := u.authorizer.RequireOwner(ctx, key.Owner()); err != nil {
		return err
	}

	return u.txManager.WithinTx(ctx, func(repos OwnershipRepositories) error {
		if _, err := repos.Ownership.GetForUpdate(ctx, key); err != nil {
			return err
		}

		borrowed, err := repos.Transaction.SumBorrowedQuantity(ctx, key)
		if err != nil {
			return err
		}
		if borrowed > 0 {
			return domain.ErrOwnershipInUse
		}

		pending, err := repos.Request.HasPending(ctx, key)
		if err != nil {
			return err
		}
		if pending {
			return domain.ErrOwnershipInUse
		}

		return repos.Ownership.Delete(ctx, key)
	})
}
