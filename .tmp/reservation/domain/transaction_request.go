package domain

import "time"

type RequestStatus string

const (
	RequestExpired RequestStatus = "expired" // 照会時に導出
	Pending        RequestStatus = "pending"
	Approved       RequestStatus = "approved"
	Rejected       RequestStatus = "rejected"
	Cancelled      RequestStatus = "cancelled"
)

type TransactionRequest struct {
	ID               int
	OwnershipKey     OwnershipKey
	BorrowerID       string
	Quantity         int
	Purpose          string
	StartsAt         *time.Time // 通常申請は nil
	DueAt            time.Time
	BorrowInClubRoom bool
	Status           RequestStatus
	CreatedAt        time.Time
	DecidedAt        *time.Time
	DecidedBy        string // 承認・拒否・取消を行ったユーザー
	ReplyMessage     string
}

func (r TransactionRequest) StatusAt(now time.Time) RequestStatus {
	if r.Status == Pending && r.StartsAt != nil && !now.Before(*r.StartsAt) {
		return RequestExpired
	}

	return r.Status
}

func NewRequest(
	ownershipKey OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	startsAt *time.Time,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*TransactionRequest, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQuantity
	}

	if startsAt != nil && (!now.Before(*startsAt) || !startsAt.Before(dueAt)) {
		return nil, ErrInvalidPeriod
	}

	if !dueAt.After(now) {
		return nil, ErrInvalidDueDate
	}

	return &TransactionRequest{
		OwnershipKey:     ownershipKey,
		BorrowerID:       borrowerID,
		Quantity:         quantity,
		Purpose:          purpose,
		StartsAt:         startsAt,
		DueAt:            dueAt,
		BorrowInClubRoom: borrowInClubRoom,
		Status:           Pending,
		CreatedAt:        now,
	}, nil
}

func (r *TransactionRequest) Approve(actor string, message string, now time.Time) (*Transaction, error) {
	if r.StartsAt != nil || r.StatusAt(now) != Pending {
		return nil, ErrInvalidState
	}

	// D06: 承認で即貸出。申請内容を値として貸出へコピーする。
	loan, err := NewTransaction(
		r.OwnershipKey,
		r.BorrowerID,
		r.Quantity,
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

func (r *TransactionRequest) ApproveReservation(actor string, message string, now time.Time) (*Reservation, error) {
	if r.StartsAt == nil || r.StatusAt(now) != Pending {
		return nil, ErrInvalidState
	}

	reservation, err := NewReservation(
		r.OwnershipKey,
		r.BorrowerID,
		r.Quantity,
		r.Purpose,
		*r.StartsAt,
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

	return reservation, nil
}

func (r *TransactionRequest) Reject(actor string, message string, now time.Time) error {
	if r.StatusAt(now) != Pending {
		return ErrInvalidState
	}

	r.Status = Rejected
	r.DecidedAt = &now
	r.DecidedBy = actor
	r.ReplyMessage = message

	return nil
}

func (r *TransactionRequest) Cancel(actor string, now time.Time) error {
	if r.StatusAt(now) != Pending {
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
	ListByOwnership(key OwnershipKey) ([]*TransactionRequest, error)
	// StatusAt(now) が Pending の申請だけを対象にする。
	HasPending(key OwnershipKey, now time.Time) (bool, error)
	Create(request *TransactionRequest) (*TransactionRequest, error)
	Save(request *TransactionRequest) error
	// pending からの遷移は一度だけ。承認と対応する予約または貸出を一括で確定する。
	SaveReservationApproval(request *TransactionRequest, reservation *Reservation) (*Reservation, error)
	SaveApproval(request *TransactionRequest, transaction *Transaction) (*Transaction, error)
}
