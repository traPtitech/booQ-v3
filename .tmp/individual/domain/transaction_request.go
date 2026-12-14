package domain

import "time"

type RequestStatus string

const (
	Pending   RequestStatus = "pending"
	Approved  RequestStatus = "approved"
	Rejected  RequestStatus = "rejected"
	Cancelled RequestStatus = "cancelled"
)

type TransactionRequest struct {
	ID             int
	OwnershipID    int
	OwnerAtRequest OwnerRef

	// リクエストを送る側
	BorrowerID       string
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

func NewRequest(
	ownership Ownership,
	borrowerID string,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*TransactionRequest, error) {
	if ownership.DeletedAt != nil {
		return nil, ErrNotFound
	}

	if !dueAt.After(now) {
		return nil, ErrInvalidDueDate
	}

	return &TransactionRequest{
		OwnershipID:      ownership.ID,
		OwnerAtRequest:   ownership.Owner,
		BorrowerID:       borrowerID,
		Purpose:          purpose,
		DueAt:            dueAt,
		BorrowInClubRoom: borrowInClubRoom,
		Status:           Pending,
		CreatedAt:        now,
	}, nil
}

func (r *TransactionRequest) Approve(ownership Ownership, actor string, message string, now time.Time) (*Transaction, error) {
	if r.Status != Pending || r.OwnershipID != ownership.ID {
		return nil, ErrInvalidState
	}

	// D06: 承認で即貸出。申請内容を値として貸出へコピーする。
	loan, err := NewTransaction(
		ownership,
		r.BorrowerID,
		r.Purpose,
		r.DueAt,
		r.BorrowInClubRoom,
		&r.ID,
		now,
	)
	if err != nil {
		return nil, err
	}

	r.Status = Approved
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = message

	return loan, nil
}

func (r *TransactionRequest) Reject(actor string, message string, now time.Time) error {
	if r.Status != Pending {
		return ErrInvalidState
	}

	r.Status = Rejected
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = message

	return nil
}

func (r *TransactionRequest) Cancel(actor string, now time.Time) error {
	if r.Status != Pending {
		return ErrInvalidState
	}

	r.Status = Cancelled
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = ""

	return nil
}

type RequestRepository interface {
	GetByID(id int) (*TransactionRequest, error)
	ListByOwnership(ownershipID int) ([]*TransactionRequest, error)
	HasPending(ownershipID int) (bool, error)
	Create(request *TransactionRequest) (*TransactionRequest, error)
	Save(request *TransactionRequest) error
	// Pending からの承認と貸出作成を同時に確定する。競合時はどちらも保存しない。
	SaveApproval(request *TransactionRequest, transaction *Transaction) (*Transaction, error)
}
