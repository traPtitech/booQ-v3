package domain

import (
	"context"
	"time"
)

type RequestStatus string

const (
	Pending   RequestStatus = "pending"
	Approved  RequestStatus = "approved"
	Rejected  RequestStatus = "rejected"
	Cancelled RequestStatus = "cancelled"
)

type TransactionRequest struct {
	ID           int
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

type RequestRepository interface {
	GetByID(id int) (*TransactionRequest, error)
	ListByOwnership(key OwnershipKey) ([]*TransactionRequest, error)
	HasPending(ctx context.Context, key OwnershipKey) (bool, error)
	Create(request *TransactionRequest) (*TransactionRequest, error)
	Save(request *TransactionRequest) error
	SaveApproval(request *TransactionRequest, transaction *Transaction) (*Transaction, error)
}
