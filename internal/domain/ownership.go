package domain

import "fmt"

type LendingPolicy string

const (
	Immediate        LendingPolicy = "immediate"
	ApprovalRequired LendingPolicy = "approval_required"
	Disable          LendingPolicy = "disable"
)

type OwnershipKey struct {
	ItemID    int
	OwnerKind OwnerKind
	OwnerID   string
}

func (k OwnershipKey) Owner() OwnerRef {
	return OwnerRef{Kind: k.OwnerKind, ID: k.OwnerID}
}

type Ownership struct {
	Key      OwnershipKey
	Quantity int
	Policy   LendingPolicy
	Memo     string
}

func (o Ownership) Validate() error {
	if o.Quantity < 0 {
		return ErrInvalidQuantity
	}

	return nil
}

type Availability struct {
	Total     int
	Borrowed  int
	Available int
}

func (o Ownership) Availability(borrowed int) Availability {
	return Availability{
		Total:     o.Quantity,
		Borrowed:  borrowed,
		Available: o.Quantity - borrowed,
	}
}

func (o Ownership) RequirePolicy(policy LendingPolicy) error {
	if o.Policy == Disable {
		return ErrLendingDisabled
	}

	if o.Policy != policy {
		return fmt.Errorf("%w: require %s, but actual %s", ErrInvalidPolicy, policy, o.Policy)
	}

	return nil
}

func (o Ownership) CheckQuantity(quantity int, borrowed int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if quantity > o.Quantity-borrowed {
		return ErrInsufficientQuantity
	}

	return nil
}

type OwnershipRepository interface {
	Get(key OwnershipKey) (*Ownership, error)
	ListByItemID(itemID int) ([]*Ownership, error)
	Create(ownership *Ownership) (*Ownership, error)
	Save(ownership *Ownership) error
	Delete(key OwnershipKey) error
}
