package usecase

import (
	"time"

	"github.com/traPtitech/booQ-v3/.tmp/reservation/domain"
)

type ReservationUseCase struct {
	Inventory
}

func (u ReservationUseCase) Reserve(
	key domain.OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	startsAt time.Time,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*domain.Reservation, error) {
	o, err := u.Ownerships.Get(key)
	if err != nil {
		return nil, err
	}

	if err := o.RequirePolicy(domain.Immediate); err != nil {
		return nil, err
	}

	reservation, err := domain.NewReservation(
		key,
		borrowerID,
		quantity,
		purpose,
		startsAt,
		dueAt,
		borrowInClubRoom,
		nil,
		now,
	)
	if err != nil {
		return nil, err
	}

	if err := u.checkPeriod(o, quantity, startsAt, dueAt, now); err != nil {
		return nil, err
	}

	return u.Reservations.Create(reservation)
}

func (u ReservationUseCase) RequestReservation(
	key domain.OwnershipKey,
	borrowerID string,
	quantity int,
	purpose string,
	startsAt time.Time,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*domain.TransactionRequest, error) {
	o, err := u.Ownerships.Get(key)
	if err != nil {
		return nil, err
	}

	if err := o.RequirePolicy(domain.ApprovalRequired); err != nil {
		return nil, err
	}

	// 申請だけでは枠を確保しない。期間の空きは承認時に調べる。
	if err := o.CheckQuantity(quantity, 0); err != nil {
		return nil, err
	}

	request, err := domain.NewRequest(
		key,
		borrowerID,
		quantity,
		purpose,
		&startsAt,
		dueAt,
		borrowInClubRoom,
		now,
	)
	if err != nil {
		return nil, err
	}

	return u.Requests.Create(request)
}

func (u ReservationUseCase) ApproveReservation(
	actor string,
	id int,
	message string,
	now time.Time,
) (*domain.Reservation, error) {
	request, err := u.Requests.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.StartsAt == nil || request.StatusAt(now) != domain.Pending {
		return nil, domain.ErrInvalidState
	}

	o, err := u.Ownerships.Get(request.OwnershipKey)
	if err != nil {
		return nil, err
	}

	if err := o.RequirePolicy(domain.ApprovalRequired); err != nil {
		return nil, err
	}

	if err := u.checkPeriod(o, request.Quantity, *request.StartsAt, request.DueAt, now); err != nil {
		return nil, err
	}

	next := *request
	reservation, err := next.ApproveReservation(actor, message, now)
	if err != nil {
		return nil, err
	}

	return u.Requests.SaveReservationApproval(&next, reservation)
}

func (u ReservationUseCase) CancelReservation(id int, now time.Time) error {
	reservation, err := u.Reservations.GetByID(id)
	if err != nil {
		return err
	}

	next := *reservation
	if err := next.Cancel(now); err != nil {
		return err
	}

	return u.Reservations.SaveCancellation(&next)
}

func (u ReservationUseCase) Checkout(id int, now time.Time) (*domain.Transaction, error) {
	reservation, err := u.Reservations.GetByID(id)
	if err != nil {
		return nil, err
	}

	o, err := u.Ownerships.Get(reservation.OwnershipKey)
	if err != nil {
		return nil, err
	}

	if o.Policy == domain.Disable {
		return nil, domain.ErrLendingDisabled
	}

	// 確保済みの枠を貸出に置き換えるため、ここでは実物の残数だけを見る。
	borrowed, err := u.Transactions.SumBorrowedQuantity(o.Key)
	if err != nil {
		return nil, err
	}

	next := *reservation
	loan, err := next.Checkout(o.Availability(borrowed).Available, now)
	if err != nil {
		return nil, err
	}

	return u.Reservations.SaveCheckout(&next, loan)
}

func (u ReservationUseCase) GetReservation(id int, now time.Time) (*domain.Reservation, error) {
	reservation, err := u.Reservations.GetByID(id)
	if err != nil {
		return nil, err
	}

	result := *reservation
	result.Status = reservation.StatusAt(now)

	return &result, nil
}

func (u ReservationUseCase) ListReservations(key domain.OwnershipKey, now time.Time) ([]*domain.Reservation, error) {
	reservations, err := u.Reservations.ListByOwnership(key)
	if err != nil {
		return nil, err
	}

	results := make([]*domain.Reservation, 0, len(reservations))
	for _, reservation := range reservations {
		result := *reservation
		result.Status = reservation.StatusAt(now)
		results = append(results, &result)
	}

	return results, nil
}
