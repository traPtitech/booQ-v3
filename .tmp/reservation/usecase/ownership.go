package usecase

import (
	"time"

	"github.com/traPtitech/booQ-v3/.tmp/reservation/domain"
)

type OwnershipUseCase struct {
	Items domain.ItemRepository
	Inventory
}

// どの貸出経路でも同じ所有単位で在庫を調べる。
// 残数確認から保存までは同一キーで直列化する契約。排他制御の実装は省略。
type Inventory struct {
	Reservations domain.ReservationRepository
	Ownerships   domain.OwnershipRepository
	Requests     domain.RequestRepository
	Transactions domain.TransactionRepository
}

func (u OwnershipUseCase) ListOwnerships(itemID int) ([]*domain.Ownership, error) {
	return u.Ownerships.ListByItemID(itemID)
}

func (u OwnershipUseCase) CreateOwnership(o domain.Ownership) (*domain.Ownership, error) {
	if _, err := u.Items.GetByID(o.Key.ItemID); err != nil {
		return nil, err
	}

	if err := o.Validate(); err != nil {
		return nil, err
	}

	// User / Group の存在解決は外部の関心事。認可は全許可。
	return u.Ownerships.Create(&o)
}

func (u Inventory) GetAvailability(key domain.OwnershipKey) (domain.Availability, error) {
	o, err := u.Ownerships.Get(key)
	if err != nil {
		return domain.Availability{}, err
	}

	n, err := u.Transactions.SumBorrowedQuantity(key)
	if err != nil {
		return domain.Availability{}, err
	}

	return o.Availability(n), nil
}

func (u Inventory) GetAvailabilityForPeriod(
	key domain.OwnershipKey,
	startsAt time.Time,
	dueAt time.Time,
	now time.Time,
) (domain.PeriodAvailability, error) {
	ownership, err := u.Ownerships.Get(key)
	if err != nil {
		return domain.PeriodAvailability{}, err
	}

	return u.availability(ownership, startsAt, &dueAt, now)
}

func (u Inventory) availability(
	ownership *domain.Ownership,
	from time.Time,
	until *time.Time,
	now time.Time,
) (domain.PeriodAvailability, error) {
	reservations, err := u.Reservations.ListConfirmed(ownership.Key, from, until)
	if err != nil {
		return domain.PeriodAvailability{}, err
	}

	loans, err := u.Transactions.ListBorrowed(ownership.Key)
	if err != nil {
		return domain.PeriodAvailability{}, err
	}

	return ownership.AvailabilityForPeriod(from, until, reservations, loans, now)
}

func (u Inventory) checkPeriod(
	ownership *domain.Ownership,
	quantity int,
	startsAt time.Time,
	dueAt time.Time,
	now time.Time,
) error {
	availability, err := u.availability(ownership, startsAt, &dueAt, now)
	if err != nil {
		return err
	}

	return ownership.CheckQuantity(quantity, availability.Peak)
}

type UpdateOwnershipCommand struct {
	Owner    domain.OwnerRef
	Quantity int
	Policy   domain.LendingPolicy
	Memo     string
}

func (u OwnershipUseCase) UpdateOwnership(key domain.OwnershipKey, cmd UpdateOwnershipCommand, now time.Time) error {
	o, err := u.Ownerships.Get(key)
	if err != nil {
		return err
	}

	if cmd.Owner != key.Owner() {
		// TODO(design D01/D09/D11): 所有者変更でキーも変わる。
		// 過去の参照維持と移転先に同じキーがある場合の統合方針は未決。
		return ErrDesignPending
	}

	if cmd.Policy != o.Policy {
		if err := u.ensureNoPlans(key, now); err != nil {
			return err
		}
	}

	// 全期間のピークには今の未返却分も含まれる。
	availability, err := u.availability(o, now, nil, now)
	if err != nil {
		return err
	}

	next := *o
	if err := next.ChangeSettings(cmd.Quantity, cmd.Policy, cmd.Memo, availability.Peak); err != nil {
		return err
	}

	return u.Ownerships.Save(&next)
}

// R05: 有効な申請・確定予約がある間は Policy の変更と削除を保留する。
func (u OwnershipUseCase) ensureNoPlans(key domain.OwnershipKey, now time.Time) error {
	pending, err := u.Requests.HasPending(key, now)
	if err != nil {
		return err
	}

	reservations, err := u.Reservations.ListConfirmed(key, now, nil)
	if err != nil {
		return err
	}

	if pending || len(reservations) > 0 {
		return domain.ErrOwnershipInUse
	}

	return nil
}

func (u OwnershipUseCase) EnsureUnused(key domain.OwnershipKey, now time.Time) error {
	borrowed, err := u.Transactions.SumBorrowedQuantity(key)
	if err != nil {
		return err
	}

	if borrowed > 0 {
		return domain.ErrOwnershipInUse
	}

	return u.ensureNoPlans(key, now)
}

func (u OwnershipUseCase) DeleteOwnership(key domain.OwnershipKey, now time.Time) error {
	if _, err := u.Ownerships.Get(key); err != nil {
		return err
	}

	if err := u.EnsureUnused(key, now); err != nil {
		return err
	}

	return u.Ownerships.Delete(key)
}
