package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestParseTransactionStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.TransactionStatus
		wantErr error
	}{
		{
			name:  "success: borrowed",
			input: "borrowed",
			want:  domain.Borrowed,
		},
		{
			name:  "success: returned",
			input: "returned",
			want:  domain.Returned,
		},
		{
			name:    "failure: empty string",
			input:   "",
			wantErr: domain.ErrInvalidTransactionStatus,
		},
		{
			name:    "failure: unknown value",
			input:   "unknown",
			wantErr: domain.ErrInvalidTransactionStatus,
		},
		{
			name:    "failure: uppercase",
			input:   "BORROWED",
			wantErr: domain.ErrInvalidTransactionStatus,
		},
		{
			name:    "failure: surrounding spaces",
			input:   " borrowed ",
			wantErr: domain.ErrInvalidTransactionStatus,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.ParseTransactionStatus(tc.input)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNewTransaction(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}

	tests := []struct {
		name     string
		quantity int
		dueAt    time.Time
		want     domain.Transaction
		wantErr  error
	}{
		{
			name:     "success: direct loan",
			quantity: 2,
			dueAt:    now.Add(time.Hour),
			want: domain.Transaction{
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         2,
				Purpose:          "読書",
				DueAt:            now.Add(time.Hour),
				BorrowInClubRoom: true,
				Status:           domain.Borrowed,
				CheckedOutAt:     now,
			},
		},
		{
			name:     "failure: zero quantity",
			quantity: 0,
			dueAt:    now.Add(time.Hour),
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: negative quantity",
			quantity: -1,
			dueAt:    now.Add(time.Hour),
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: due now",
			quantity: 1,
			dueAt:    now,
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: due in the past",
			quantity: 1,
			dueAt:    now.Add(-time.Hour),
			wantErr:  domain.ErrInvalidDueDate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewTransaction(key, "alice", tc.quantity, "読書", tc.dueAt, true, now)

			require.ErrorIs(t, err, tc.wantErr)
			want := tc.want
			if tc.wantErr == nil {
				assert.NotEqual(t, uuid.Nil, got.ID)
				want.ID = got.ID
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestTransactionReturn(t *testing.T) {
	checkedOutAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	dueAt := checkedOutAt.Add(time.Hour)
	original := domain.Transaction{
		ID:           uuid.New(),
		Quantity:     2,
		RequestID:    new(uuid.New()),
		Status:       domain.Borrowed,
		CheckedOutAt: checkedOutAt,
		DueAt:        dueAt,
	}

	tests := []struct {
		name    string
		status  domain.TransactionStatus
		now     time.Time
		message string
		wantErr error
	}{
		{
			name:    "success: return all borrowed items",
			status:  domain.Borrowed,
			now:     checkedOutAt.Add(time.Minute),
			message: "返却しました",
		},
		{
			name:   "success: overdue return without message",
			status: domain.Borrowed,
			now:    dueAt.Add(time.Hour),
		},
		{
			name:    "failure: already returned",
			status:  domain.Returned,
			now:     dueAt.Add(time.Hour),
			wantErr: domain.ErrInvalidState,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := original
			input.Status = tc.status
			transaction := input

			got, err := transaction.Return(tc.message, tc.now)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, input, transaction)
			if tc.wantErr != nil {
				assert.Equal(t, domain.Transaction{}, got)
				return
			}

			want := input
			want.Status = domain.Returned
			want.ReturnedAt = &tc.now
			want.ReturnMessage = tc.message
			assert.Equal(t, want, got)
		})
	}
}
