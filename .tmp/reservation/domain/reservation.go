package domain

import "time"

type ReservationStatus string

const (
	Confirmed            ReservationStatus = "confirmed"
	CheckedOut           ReservationStatus = "checked_out"
	ReservationCancelled ReservationStatus = "cancelled"
	ReservationExpired   ReservationStatus = "expired" // StatusAt で導出
)

type Reservation struct {
	ID               int
	OwnershipKey     OwnershipKey
	BorrowerID       string
	Quantity         int
	Purpose          string
	BorrowInClubRoom bool
	StartsAt         time.Time
	DueAt            time.Time
	RequestID        *int
	Status           ReservationStatus
	CreatedAt        time.Time
	CancelledAt      *time.Time
}

func NewReservation(
	key OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	startsAt time.Time,
	dueAt time.Time,
	borrowInClubRoom bool,
	requestID *int,
	now time.Time,
) (*Reservation, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQuantity
	}

	if !now.Before(startsAt) || !startsAt.Before(dueAt) {
		return nil, ErrInvalidPeriod
	}

	return &Reservation{
		OwnershipKey:     key,
		BorrowerID:       borrowerID,
		Quantity:         quantity,
		Purpose:          purpose,
		BorrowInClubRoom: borrowInClubRoom,
		StartsAt:         startsAt,
		DueAt:            dueAt,
		RequestID:        requestID,
		Status:           Confirmed,
		CreatedAt:        now,
	}, nil
}

func (r Reservation) StatusAt(now time.Time) ReservationStatus {
	if r.Status == Confirmed && !now.Before(r.DueAt) {
		return ReservationExpired
	}

	return r.Status
}

func (r *Reservation) Cancel(now time.Time) error {
	if r.StatusAt(now) != Confirmed {
		return ErrInvalidState
	}

	r.Status = ReservationCancelled
	r.CancelledAt = &now
	return nil
}

func (r *Reservation) Checkout(onHand int, now time.Time) (*Transaction, error) {
	if r.StatusAt(now) != Confirmed || now.Before(r.StartsAt) {
		return nil, ErrInvalidState
	}

	// 延滞で実物が足りなければ、確定状態のまま再試行できる。
	if onHand < r.Quantity {
		return nil, ErrInsufficientQuantity
	}

	loan, err := NewTransaction(
		r.OwnershipKey,
		r.BorrowerID,
		r.Quantity,
		r.Purpose,
		r.DueAt,
		r.BorrowInClubRoom,
		nil,
		now,
	)
	if err != nil {
		return nil, err
	}

	loan.ReservationID = &r.ID
	r.Status = CheckedOut
	return loan, nil
}

type ReservationRepository interface {
	GetByID(id int) (*Reservation, error)
	ListByOwnership(key OwnershipKey) ([]*Reservation, error)
	// [from, until) と重なる確定予約。until が nil なら将来の全期間。
	ListConfirmed(key OwnershipKey, from time.Time, until *time.Time) ([]*Reservation, error)

	Create(reservation *Reservation) (*Reservation, error)
	// 取消と受取は排他。受取では予約の更新と貸出作成を同時に確定する。
	SaveCancellation(reservation *Reservation) error
	SaveCheckout(reservation *Reservation, transaction *Transaction) (*Transaction, error)
}
