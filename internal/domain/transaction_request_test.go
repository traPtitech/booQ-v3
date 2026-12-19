package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestParseRequestStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.RequestStatus
		wantErr error
	}{
		{
			name:  "success: pending",
			input: "pending",
			want:  domain.Pending,
		},
		{
			name:  "success: approved",
			input: "approved",
			want:  domain.Approved,
		},
		{
			name:  "success: rejected",
			input: "rejected",
			want:  domain.Rejected,
		},
		{
			name:  "success: cancelled",
			input: "cancelled",
			want:  domain.Cancelled,
		},
		{
			name:    "failure: empty string",
			input:   "",
			wantErr: domain.ErrInvalidRequestStatus,
		},
		{
			name:    "failure: unknown value",
			input:   "unknown",
			wantErr: domain.ErrInvalidRequestStatus,
		},
		{
			name:    "failure: uppercase",
			input:   "PENDING",
			wantErr: domain.ErrInvalidRequestStatus,
		},
		{
			name:    "failure: surrounding spaces",
			input:   " pending ",
			wantErr: domain.ErrInvalidRequestStatus,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.ParseRequestStatus(tc.input)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNewTransactionRequest(t *testing.T) {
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
		want     domain.TransactionRequest
		wantErr  error
	}{
		{
			name:     "success: pending request",
			quantity: 2,
			dueAt:    now.Add(time.Hour),
			want: domain.TransactionRequest{
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         2,
				Purpose:          "読書",
				DueAt:            now.Add(time.Hour),
				BorrowInClubRoom: true,
				Status:           domain.Pending,
				CreatedAt:        now,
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
			got, err := domain.NewTransactionRequest(key, "alice", tc.quantity, "読書", tc.dueAt, true, now)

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

func TestTransactionRequestApprove(t *testing.T) {
	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	dueAt := createdAt.Add(time.Hour)
	id := uuid.New()
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}

	tests := []struct {
		name            string
		status          domain.RequestStatus
		now             time.Time
		quantity        int
		wantTransaction domain.Transaction
		wantErr         error
	}{
		{
			name:     "success: approve and start loan",
			status:   domain.Pending,
			now:      createdAt.Add(time.Minute),
			quantity: 2,
			wantTransaction: domain.Transaction{
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         2,
				Purpose:          "読書",
				DueAt:            dueAt,
				BorrowInClubRoom: true,
				RequestID:        &id,
				Status:           domain.Borrowed,
				CheckedOutAt:     createdAt.Add(time.Minute),
			},
		},
		{
			name:     "failure: due at approval time",
			status:   domain.Pending,
			now:      dueAt,
			quantity: 1,
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: expired request",
			status:   domain.Pending,
			now:      dueAt.Add(time.Minute),
			quantity: 1,
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: invalid requested quantity",
			status:   domain.Pending,
			now:      createdAt.Add(time.Minute),
			quantity: 0,
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: already approved",
			status:   domain.Approved,
			now:      createdAt.Add(time.Minute),
			quantity: 1,
			wantErr:  domain.ErrInvalidState,
		},
		{
			name:     "failure: already rejected",
			status:   domain.Rejected,
			now:      createdAt.Add(time.Minute),
			quantity: 1,
			wantErr:  domain.ErrInvalidState,
		},
		{
			name:     "failure: already cancelled",
			status:   domain.Cancelled,
			now:      createdAt.Add(time.Minute),
			quantity: 1,
			wantErr:  domain.ErrInvalidState,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := domain.TransactionRequest{
				ID:               id,
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         tc.quantity,
				Purpose:          "読書",
				DueAt:            dueAt,
				BorrowInClubRoom: true,
				Status:           tc.status,
				CreatedAt:        createdAt,
			}
			request := original

			got, transaction, err := request.Approve("bob", "返信", tc.now)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, original, request)
			if tc.wantErr != nil {
				assert.Equal(t, domain.TransactionRequest{}, got)
				assert.Equal(t, domain.Transaction{}, transaction)
				return
			}

			want := original
			want.Status = domain.Approved
			want.DecidedAt = &tc.now
			want.DecidedBy = "bob"
			want.ReplyMessage = "返信"
			assert.Equal(t, want, got)

			assert.NotEqual(t, uuid.Nil, transaction.ID)
			assert.NotEqual(t, id, transaction.ID)
			wantTransaction := tc.wantTransaction
			wantTransaction.ID = transaction.ID
			assert.Equal(t, wantTransaction, transaction)
			assert.NotSame(t, &request.ID, transaction.RequestID)
			assert.NotSame(t, &got.ID, transaction.RequestID)
		})
	}
}

func TestTransactionRequestReject(t *testing.T) {
	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	dueAt := createdAt.Add(time.Hour)
	id := uuid.New()
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}

	tests := []struct {
		name    string
		status  domain.RequestStatus
		now     time.Time
		wantErr error
	}{
		{
			name:   "success: reject with reply",
			status: domain.Pending,
			now:    createdAt.Add(time.Minute),
		},
		{
			name:   "success: reject an expired request",
			status: domain.Pending,
			now:    dueAt.Add(time.Minute),
		},
		{
			name:    "failure: already approved",
			status:  domain.Approved,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: already rejected",
			status:  domain.Rejected,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: already cancelled",
			status:  domain.Cancelled,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := domain.TransactionRequest{
				ID:               id,
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         1,
				Purpose:          "読書",
				DueAt:            dueAt,
				BorrowInClubRoom: true,
				Status:           tc.status,
				CreatedAt:        createdAt,
			}
			request := original

			got, err := request.Reject("bob", "返信", tc.now)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, original, request)
			if tc.wantErr != nil {
				assert.Equal(t, domain.TransactionRequest{}, got)
				return
			}

			want := original
			want.Status = domain.Rejected
			want.DecidedAt = &tc.now
			want.DecidedBy = "bob"
			want.ReplyMessage = "返信"
			assert.Equal(t, want, got)
		})
	}
}

func TestTransactionRequestCancel(t *testing.T) {
	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	dueAt := createdAt.Add(time.Hour)
	id := uuid.New()
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}

	tests := []struct {
		name    string
		status  domain.RequestStatus
		now     time.Time
		wantErr error
	}{
		{
			name:   "success: cancel request",
			status: domain.Pending,
			now:    createdAt.Add(time.Minute),
		},
		{
			name:   "success: cancel an expired request",
			status: domain.Pending,
			now:    dueAt.Add(time.Minute),
		},
		{
			name:    "failure: already approved",
			status:  domain.Approved,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: already rejected",
			status:  domain.Rejected,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: already cancelled",
			status:  domain.Cancelled,
			now:     createdAt.Add(time.Minute),
			wantErr: domain.ErrInvalidState,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := domain.TransactionRequest{
				ID:               id,
				OwnershipKey:     key,
				BorrowerID:       "alice",
				Quantity:         1,
				Purpose:          "読書",
				DueAt:            dueAt,
				BorrowInClubRoom: true,
				Status:           tc.status,
				CreatedAt:        createdAt,
			}
			request := original

			got, err := request.Cancel("alice", tc.now)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, original, request)
			if tc.wantErr != nil {
				assert.Equal(t, domain.TransactionRequest{}, got)
				return
			}

			want := original
			want.Status = domain.Cancelled
			want.DecidedAt = &tc.now
			want.DecidedBy = "alice"
			assert.Equal(t, want, got)
		})
	}
}
