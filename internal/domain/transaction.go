package domain

import (
	"context"
	"time"
)

type TransactionStatus string

const (
	Borrowed TransactionStatus = "borrowed"
	Returned TransactionStatus = "returned"
)

type Transaction struct {
	ID               int
	OwnershipKey     OwnershipKey
	BorrowerID       string
	Quantity         int
	Purpose          string
	DueAt            time.Time
	BorrowInClubRoom bool
	RequestID        *int // 自由貸出では nil。
	Status           TransactionStatus
	CheckedOutAt     time.Time
	ReturnedAt       *time.Time
	ReturnMessage    string
}

type TransactionRepository interface {
	GetByID(id int) (*Transaction, error)
	ListByOwnership(key OwnershipKey) ([]*Transaction, error)
	SumBorrowedQuantity(ctx context.Context, key OwnershipKey) (int, error)
	Create(transaction *Transaction) (*Transaction, error)
	Save(transaction *Transaction) error
}
