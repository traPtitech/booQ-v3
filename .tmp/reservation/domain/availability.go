package domain

import (
	"slices"
	"time"
)

type PeriodAvailability struct {
	Total     int
	Peak      int
	Available int
}

// [from, until) の同時使用予定数を集計する。減数の判定では until を nil にする。
func (o Ownership) AvailabilityForPeriod(
	from time.Time,
	until *time.Time,
	reservations []*Reservation,
	loans []*Transaction,
	now time.Time,
) (PeriodAvailability, error) {
	if from.Before(now) || (until != nil && !from.Before(*until)) {
		return PeriodAvailability{}, ErrInvalidPeriod
	}

	// 同じ瞬間の開始と終了をまとめる。13 時返却と 13 時開始は重複しない。
	changes := make(map[time.Time]int)
	add := func(start time.Time, end *time.Time, quantity int) {
		if start.Before(from) {
			start = from
		}
		if until != nil && (end == nil || end.After(*until)) {
			end = until
		}
		if end != nil && !start.Before(*end) {
			return
		}

		changes[start.UTC()] += quantity
		if end != nil {
			changes[end.UTC()] -= quantity
		}
	}

	for _, reservation := range reservations {
		if reservation.OwnershipKey == o.Key && reservation.StatusAt(now) == Confirmed {
			add(reservation.StartsAt, &reservation.DueAt, reservation.Quantity)
		}
	}

	for _, loan := range loans {
		if loan.OwnershipKey != o.Key || loan.Status != Borrowed {
			continue
		}

		end := &loan.DueAt
		if !now.Before(loan.DueAt) {
			end = nil // 延滞分は返却まで全期間を占有する。
		}
		add(loan.CheckedOutAt, end, loan.Quantity)
	}

	times := make([]time.Time, 0, len(changes))
	for instant := range changes {
		times = append(times, instant)
	}
	slices.SortFunc(times, time.Time.Compare)

	used := 0
	peak := 0
	for _, instant := range times {
		used += changes[instant]
		peak = max(peak, used)
	}

	return PeriodAvailability{
		Total:     o.Quantity,
		Peak:      peak,
		Available: max(0, o.Quantity-peak),
	}, nil
}
