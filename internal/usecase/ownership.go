package usecase

import (
	"context"

	"github.com/traPtitech/booQ-v3/internal/domain"
)

type OwnershipUseCase interface {
	ListOwnership(ctx context.Context, itemID int) ([]*domain.Ownership, error)
	CreateOwnership(ctx context.Context, ownership domain.Ownership) (*domain.Ownership, error)
	UpdateOwnership(ctx context.Context, key domain.OwnershipKey, cmd UpdateOwnershipCommand) (*domain.Ownership, error)
	DeleteOwnership(ctx context.Context, key domain.OwnershipKey) error
}

type UpdateOwnershipCommand struct {
	Owner    domain.OwnerRef
	Quantity int
	Policy   domain.LendingPolicy
	Memo     string
}

type ownershipUseCase struct {
	itemRepo        domain.ItemRepository
	ownershipRepo   domain.OwnershipRepository
	requestRepo     domain.RequestRepository
	transactionRepo domain.TransactionRepository
}

func NewOwnershipUseCase(
	itemRepo domain.ItemRepository,
	ownershipRepo domain.OwnershipRepository,
	requestRepo domain.RequestRepository,
	transactionRepo domain.TransactionRepository,
) OwnershipUseCase {
	return &ownershipUseCase{
		itemRepo:        itemRepo,
		ownershipRepo:   ownershipRepo,
		requestRepo:     requestRepo,
		transactionRepo: transactionRepo,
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

func (u *ownershipUseCase) UpdateOwnership(
	ctx context.Context,
	key domain.OwnershipKey,
	cmd UpdateOwnershipCommand,
) (*domain.Ownership, error) {
	current, err := u.ownershipRepo.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	if cmd.Owner != key.Owner() {
		return nil, domain.ErrOwnerChangeNotAllowed
	}

	if cmd.Policy != current.Policy {
		pending, err := u.requestRepo.HasPending(ctx, key)
		if err != nil {
			return nil, err
		}
		if pending {
			return nil, domain.ErrOwnershipInUse
		}
	}

	borrowed, err := u.transactionRepo.SumBorrowedQuantity(ctx, key)
	if err != nil {
		return nil, err
	}

	next, err := current.ChangeSettings(cmd.Quantity, cmd.Policy, cmd.Memo, borrowed)
	if err != nil {
		return nil, err
	}

	if err := u.ownershipRepo.Save(ctx, &next); err != nil {
		return nil, err
	}

	return &next, nil
}

func (u *ownershipUseCase) DeleteOwnership(ctx context.Context, key domain.OwnershipKey) error {
	if _, err := u.ownershipRepo.Get(ctx, key); err != nil {
		return err
	}

	borrowed, err := u.transactionRepo.SumBorrowedQuantity(ctx, key)
	if err != nil {
		return err
	}
	if borrowed > 0 {
		return domain.ErrOwnershipInUse
	}

	pending, err := u.requestRepo.HasPending(ctx, key)
	if err != nil {
		return err
	}
	if pending {
		return domain.ErrOwnershipInUse
	}

	return u.ownershipRepo.Delete(ctx, key)
}
