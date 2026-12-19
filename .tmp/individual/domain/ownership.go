package domain

import "time"

type LendingPolicy string

const (
	Immediate        LendingPolicy = "immediate"
	ApprovalRequired LendingPolicy = "approval_required"
	Disable          LendingPolicy = "disable"
)

// ID は現物に固定する。所有者が変わっても ID と ItemID は変わらない。
type Ownership struct {
	ID        int
	ItemID    int
	Owner     OwnerRef
	Policy    LendingPolicy
	Memo      string
	DeletedAt *time.Time
}

func (o Ownership) Validate() error {
	if err := o.Owner.Validate(); err != nil {
		return err
	}

	switch o.Policy {
	case Immediate, ApprovalRequired, Disable:
		return nil
	}

	return ErrInvalidPolicy
}

func (o Ownership) requirePolicy(policy LendingPolicy) error {
	if o.DeletedAt != nil {
		return ErrNotFound
	}

	if o.Policy == Disable {
		return ErrLendingDisabled
	}

	if o.Policy != policy {
		return ErrInvalidPolicy
	}

	return nil
}

func (o Ownership) CanBorrowImmediately(borrowed bool) error {
	if err := o.requirePolicy(Immediate); err != nil {
		return err
	}

	if borrowed {
		return ErrAlreadyBorrowed
	}

	return nil
}

// D05: 貸出中でも申請できる。申請だけでは個体を確保しない。
func (o Ownership) CanRequest() error {
	return o.requirePolicy(ApprovalRequired)
}

func (o Ownership) CanApprove(borrowed bool) error {
	if err := o.requirePolicy(ApprovalRequired); err != nil {
		return err
	}

	if borrowed {
		return ErrAlreadyBorrowed
	}

	return nil
}

func (o *Ownership) ChangeSettings(owner OwnerRef, policy LendingPolicy, memo string, inUse bool) error {
	if o.DeletedAt != nil {
		return ErrNotFound
	}

	if inUse && (owner != o.Owner || policy != o.Policy) {
		return ErrOwnershipInUse
	}

	next := *o
	next.Owner = owner
	next.Policy = policy
	next.Memo = memo
	if err := next.Validate(); err != nil {
		return err
	}

	*o = next
	return nil
}

type OwnershipRepository interface {
	// 通常の取得・一覧は論理削除済みの個体を除く。履歴は OwnershipID で参照できる。
	GetByID(id int) (*Ownership, error)
	ListByItemID(itemID int) ([]*Ownership, error)

	// 同じ Item と所有者の組でも毎回新しい ID を発行する。
	Create(ownership *Ownership) (*Ownership, error)
	Save(ownership *Ownership) error
	SoftDelete(id int, now time.Time) error
}
