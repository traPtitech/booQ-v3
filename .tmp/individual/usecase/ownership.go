package usecase

import (
	"time"

	"github.com/traPtitech/booQ-v3/.tmp/individual/domain"
)

type OwnershipUseCase struct {
	Items        domain.ItemRepository
	Ownerships   domain.OwnershipRepository
	Requests     domain.RequestRepository
	Transactions domain.TransactionRepository
}

func (u OwnershipUseCase) ListOwnerships(itemID int) ([]*domain.Ownership, error) {
	return u.Ownerships.ListByItemID(itemID)
}

func (u OwnershipUseCase) CreateOwnership(
	itemID int,
	owner domain.OwnerRef,
	policy domain.LendingPolicy,
	memo string,
) (*domain.Ownership, error) {
	if _, err := u.Items.GetByID(itemID); err != nil {
		return nil, err
	}

	o := domain.Ownership{
		ItemID: itemID,
		Owner:  owner,
		Policy: policy,
		Memo:   memo,
	}
	if err := o.Validate(); err != nil {
		return nil, err
	}

	return u.Ownerships.Create(&o)
}

// OnHand は Disable も含む手元の個体数。
type Availability struct {
	Total    int
	Borrowed int
	OnHand   int
}

func (u OwnershipUseCase) GetAvailability(itemID int, owner domain.OwnerRef) (Availability, error) {
	if err := owner.Validate(); err != nil {
		return Availability{}, err
	}

	copies, err := u.Ownerships.ListByItemID(itemID)
	if err != nil {
		return Availability{}, err
	}

	borrowed, err := u.Transactions.BorrowedOwnershipIDs(itemID)
	if err != nil {
		return Availability{}, err
	}

	var result Availability
	for _, o := range copies {
		if o.Owner != owner {
			continue
		}

		result.Total++
		if borrowed[o.ID] {
			result.Borrowed++
		}
	}
	result.OnHand = result.Total - result.Borrowed

	return result, nil
}

type UpdateOwnershipCommand struct {
	Owner  domain.OwnerRef
	Policy domain.LendingPolicy
	Memo   string
}

func (u OwnershipUseCase) UpdateOwnership(id int, cmd UpdateOwnershipCommand) error {
	o, err := u.Ownerships.GetByID(id)
	if err != nil {
		return err
	}

	inUse, err := u.inUse(id)
	if err != nil {
		return err
	}

	next := *o
	if err := next.ChangeSettings(cmd.Owner, cmd.Policy, cmd.Memo, inUse); err != nil {
		return err
	}

	return u.Ownerships.Save(&next)
}

func (u OwnershipUseCase) inUse(id int) (bool, error) {
	borrowed, err := u.Transactions.HasBorrowed(id)
	if err != nil {
		return false, err
	}

	if borrowed {
		return true, nil
	}

	return u.Requests.HasPending(id)
}

func (u OwnershipUseCase) EnsureUnused(id int) error {
	inUse, err := u.inUse(id)
	if err != nil {
		return err
	}

	if inUse {
		return domain.ErrOwnershipInUse
	}

	return nil
}

func (u OwnershipUseCase) DeleteOwnership(id int, now time.Time) error {
	if _, err := u.Ownerships.GetByID(id); err != nil {
		return err
	}

	if err := u.EnsureUnused(id); err != nil {
		return err
	}

	return u.Ownerships.SoftDelete(id, now)
}
