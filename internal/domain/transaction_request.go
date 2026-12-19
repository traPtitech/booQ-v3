package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type RequestStatus string

const (
	Pending   RequestStatus = "pending"
	Approved  RequestStatus = "approved"
	Rejected  RequestStatus = "rejected"
	Cancelled RequestStatus = "cancelled"
)

func ParseRequestStatus(s string) (RequestStatus, error) {
	switch status := RequestStatus(s); status {
	case Pending, Approved, Rejected, Cancelled:
		return status, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRequestStatus, s)
	}
}

type TransactionRequest struct {
	ID           uuid.UUID
	OwnershipKey OwnershipKey

	// リクエストを送る側
	BorrowerID       string
	Quantity         int
	Purpose          string
	DueAt            time.Time
	BorrowInClubRoom bool
	Status           RequestStatus
	CreatedAt        time.Time

	// 返答側
	DecidedAt    *time.Time
	DecidedBy    string
	ReplyMessage string
}

func NewTransactionRequest(
	key OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (TransactionRequest, error) {
	if err := validateBorrowing(quantity, dueAt, now); err != nil {
		return TransactionRequest{}, err
	}

	return TransactionRequest{
		ID:               uuid.New(),
		OwnershipKey:     key,
		BorrowerID:       borrowerID,
		Quantity:         quantity,
		Purpose:          purpose,
		DueAt:            dueAt,
		BorrowInClubRoom: borrowInClubRoom,
		Status:           Pending,
		CreatedAt:        now,
	}, nil
}

func (r TransactionRequest) Approve(actor, message string, now time.Time) (TransactionRequest, Transaction, error) {
	if r.Status != Pending {
		return TransactionRequest{}, Transaction{}, ErrInvalidState
	}

	transaction, err := NewTransaction(
		r.OwnershipKey,
		r.BorrowerID,
		r.Quantity,
		r.Purpose,
		r.DueAt,
		r.BorrowInClubRoom,
		now,
	)
	if err != nil {
		return TransactionRequest{}, Transaction{}, err
	}

	transaction.RequestID = new(r.ID)

	r.Status = Approved
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = message

	return r, transaction, nil
}

func (r TransactionRequest) Reject(actor, message string, now time.Time) (TransactionRequest, error) {
	if r.Status != Pending {
		return TransactionRequest{}, ErrInvalidState
	}

	r.Status = Rejected
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = message

	return r, nil
}

func (r TransactionRequest) Cancel(actor string, now time.Time) (TransactionRequest, error) {
	if r.Status != Pending {
		return TransactionRequest{}, ErrInvalidState
	}

	r.Status = Cancelled
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = ""

	return r, nil
}

type RequestRepository interface {
	GetByID(id uuid.UUID) (*TransactionRequest, error)
	ListByOwnership(key OwnershipKey) ([]*TransactionRequest, error)
	HasPending(ctx context.Context, key OwnershipKey) (bool, error)
	Create(request *TransactionRequest) (*TransactionRequest, error)
	Save(request *TransactionRequest) error
	SaveApproval(request *TransactionRequest, transaction *Transaction) (*Transaction, error)
}
