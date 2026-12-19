package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type TransactionStatus string

const (
	Borrowed TransactionStatus = "borrowed"
	Returned TransactionStatus = "returned"
)

func ParseTransactionStatus(s string) (TransactionStatus, error) {
	switch status := TransactionStatus(s); status {
	case Borrowed, Returned:
		return status, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidTransactionStatus, s)
	}
}

type Transaction struct {
	ID               uuid.UUID
	OwnershipKey     OwnershipKey
	BorrowerID       string
	Quantity         int
	Purpose          string
	DueAt            time.Time
	BorrowInClubRoom bool
	RequestID        *uuid.UUID // 申請なしの貸出ではnil
	Status           TransactionStatus
	CheckedOutAt     time.Time
	ReturnedAt       *time.Time
	ReturnMessage    string
}

func NewTransaction(
	key OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time, // テストなどのために注入する
) (Transaction, error) {
	if err := validateBorrowing(quantity, dueAt, now); err != nil {
		return Transaction{}, err
	}

	return Transaction{
		ID:               uuid.New(),
		OwnershipKey:     key,
		BorrowerID:       borrowerID,
		Quantity:         quantity,
		Purpose:          purpose,
		DueAt:            dueAt,
		BorrowInClubRoom: borrowInClubRoom,
		Status:           Borrowed,
		CheckedOutAt:     now,
	}, nil
}

func validateBorrowing(quantity int, dueAt, now time.Time) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if !dueAt.After(now) {
		return ErrInvalidDueDate
	}

	return nil
}

func (t Transaction) Return(message string, now time.Time) (Transaction, error) {
	if t.Status != Borrowed {
		return Transaction{}, ErrInvalidState
	}

	t.Status = Returned
	t.ReturnMessage = message
	t.ReturnedAt = &now

	return t, nil
}

type TransactionRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Transaction, error)
	List(ctx context.Context, itemID *int) ([]*Transaction, error)
	SumBorrowedQuantity(ctx context.Context, key OwnershipKey) (int, error)
	Create(ctx context.Context, transaction *Transaction) (*Transaction, error)
	Save(ctx context.Context, transaction *Transaction) error
}
