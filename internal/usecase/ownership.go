package usecase

import (
	"context"

	"github.com/traPtitech/booQ-v3/internal/domain"
)

type OwnershipUseCase interface {
	ListOwnership(ctx context.Context, itemID int) ([]*domain.Ownership, error)
	CreateOwnership(ctx context.Context, ownership domain.Ownership) (*domain.Ownership, error)
	UpdateOwnership(ctx context.Context, key domain.OwnershipKey, ownership domain.Ownership) (*domain.Ownership, error)
	DeleteOwnership(ctx context.Context, key domain.OwnershipKey) error
}

type ownershipUseCase struct {
	itemRepo      domain.ItemRepository
	ownershipRepo domain.OwnershipRepository
	txManager     domain.TxManager
}

func NewOwnershipUseCase(
	itemRepo domain.ItemRepository,
	ownershipRepo domain.OwnershipRepository,
	txManager domain.TxManager,
) OwnershipUseCase {
	return &ownershipUseCase{
		itemRepo:      itemRepo,
		ownershipRepo: ownershipRepo,
		txManager:     txManager,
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

	if _, err := u.itemRepo.GetByID(ctx, ownership.Key.ItemID); err != nil {
		return nil, err
	}

	if err := ownership.Validate(); err != nil {
		return nil, err
	}

	return u.ownershipRepo.Create(ctx, &ownership)
}

func (u *ownershipUseCase) UpdateOwnership(ctx context.Context, key domain.OwnershipKey, ownership domain.Ownership) (*domain.Ownership, error) {
	var updated *domain.Ownership

	err := u.txManager.WithinTx(ctx, func(repos domain.TxRepositories) error {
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
	return u.txManager.WithinTx(ctx, func(repos domain.TxRepositories) error {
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
