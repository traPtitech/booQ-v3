package domain

import "time"

type TransactionStatus string

const (
	Borrowed TransactionStatus = "borrowed"
	Returned TransactionStatus = "returned"
)

type Transaction struct {
	ID               int
	OwnershipID      int
	OwnerAtCheckout  OwnerRef
	BorrowerID       string
	Purpose          string
	DueAt            time.Time
	BorrowInClubRoom bool
	RequestID        *int // 自由貸出では nil。
	Status           TransactionStatus
	CheckedOutAt     time.Time
	ReturnedAt       *time.Time
	ReturnMessage    string
}

func NewTransaction(
	ownership Ownership,
	borrowerID string,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	requestID *int,
	now time.Time,
) (*Transaction, error) {
	if ownership.DeletedAt != nil {
		return nil, ErrNotFound
	}

	if !dueAt.After(now) {
		return nil, ErrInvalidDueDate
	}

	return &Transaction{
		OwnershipID:      ownership.ID,
		OwnerAtCheckout:  ownership.Owner,
		BorrowerID:       borrowerID,
		Purpose:          purpose,
		DueAt:            dueAt,
		BorrowInClubRoom: borrowInClubRoom,
		RequestID:        requestID,
		Status:           Borrowed,
		CheckedOutAt:     now,
	}, nil
}

func (t *Transaction) Return(message string, now time.Time) error {
	if t.Status != Borrowed {
		return ErrInvalidState
	}

	// D10: 全量返却。期限を超えていても返却可能。
	t.Status, t.ReturnMessage, t.ReturnedAt = Returned, message, &now
	return nil
}

type TransactionRepository interface {
	GetByID(id int) (*Transaction, error)
	ListByOwnership(ownershipID int) ([]*Transaction, error)
	HasBorrowed(ownershipID int) (bool, error)
	// 指定 Item の未返却の個体 ID だけを true にする。
	BorrowedOwnershipIDs(itemID int) (map[int]bool, error)

	Create(transaction *Transaction) (*Transaction, error)
	Save(transaction *Transaction) error
}
