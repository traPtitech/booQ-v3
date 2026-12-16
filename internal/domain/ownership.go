package domain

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

type OwnershipRepository interface {
	Get(key OwnershipKey) (*Ownership, error)
	ListByItemID(itemID int) ([]*Ownership, error)
	Create(ownership *Ownership) (*Ownership, error)
	Save(ownership *Ownership) error
	Delete(key OwnershipKey) error
}
