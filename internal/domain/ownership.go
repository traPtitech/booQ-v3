package domain

import (
	"context"
	"fmt"
)

type LendingPolicy string

const (
	Immediate        LendingPolicy = "immediate"
	ApprovalRequired LendingPolicy = "approval_required"
	Disable          LendingPolicy = "disable"
)

func ParseLendingPolicy(s string) (LendingPolicy, error) {
	switch policy := LendingPolicy(s); policy {
	case Immediate, ApprovalRequired, Disable:
		return policy, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidPolicy, s)
	}
}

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

func (o Ownership) ChangeSettings(quantity int, policy LendingPolicy, memo string, borrowed int) (Ownership, error) {
	o.Quantity = quantity
	o.Policy = policy
	o.Memo = memo

	if err := o.Validate(); err != nil {
		return Ownership{}, err
	}

	if o.Availability(borrowed).Available < 0 {
		return Ownership{}, ErrInsufficientQuantity
	}

	return o, nil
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

	if quantity > o.Availability(borrowed).Available {
		return ErrInsufficientQuantity
	}

	return nil
}

type OwnershipRepository interface {
	Get(ctx context.Context, key OwnershipKey) (*Ownership, error)
	ListByItemID(ctx context.Context, itemID int) ([]*Ownership, error)
	Create(ctx context.Context, ownership *Ownership) (*Ownership, error)
	Save(ctx context.Context, ownership *Ownership) error
	Delete(ctx context.Context, key OwnershipKey) error
}

type TxOwnershipRepository interface {
	OwnershipRepository
	// GetForUpdate はOwnershipRepositoryのGetに加えて，ownershipsをロックする
	GetForUpdate(ctx context.Context, key OwnershipKey) (*Ownership, error)
}
