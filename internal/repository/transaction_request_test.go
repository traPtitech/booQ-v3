package repository

import (
	"database/sql"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func newRequestForTest(tx *sql.Tx) domain.RequestRepository {
	return NewRequestRepository(tx)
}

func TestRequestRepositoryGetByID(t *testing.T) {
	ctx := t.Context()
	db := setupTestDB(t)
	repo := NewRequestRepository(db)

	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	created := time.Date(2026, 1, 1, 10, 0, 0, 123456000, jst)
	decided := created.Add(time.Hour)
	due := created.Add(24 * time.Hour)
	activeID := uuid.New()
	historyID := uuid.New()

	_, err = db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
        VALUES (1, '本', '', '', NOW(), NOW(), NULL),
               (2, '削除済み', '', '', NOW(), NOW(), NOW())`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
        VALUES (1, 'user', 'alice', 3, 'approval_required', ''),
               (2, 'group', 'team', 3, 'approval_required', '')`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO transaction_requests (
            id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose, due_at,
            borrow_in_club_room, status, created_at, decided_at, decided_by, reply_message
        ) VALUES
            (?, 1, 'user', 'alice', 'bob', 2, '読書', ?, true, 'pending', ?, NULL, NULL, ''),
            (?, 2, 'group', 'team', 'eve', 1, '展示', ?, false, 'approved', ?, ?, 'alice', '承認します')`,
		activeID, due, created, historyID, due, created, decided)
	require.NoError(t, err)

	tests := []struct {
		name    string
		id      uuid.UUID
		want    *domain.TransactionRequest
		wantErr error
	}{
		{
			name: "success: pending request without decision",
			id:   activeID,
			want: &domain.TransactionRequest{
				ID: activeID,
				OwnershipKey: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				BorrowerID:       "bob",
				Quantity:         2,
				Purpose:          "読書",
				DueAt:            due,
				BorrowInClubRoom: true,
				Status:           domain.Pending,
				CreatedAt:        created,
			},
		},
		{
			name: "success: approved request for deleted item",
			id:   historyID,
			want: &domain.TransactionRequest{
				ID: historyID,
				OwnershipKey: domain.OwnershipKey{
					ItemID:    2,
					OwnerKind: domain.OwnerGroup,
					OwnerID:   "team",
				},
				BorrowerID:   "eve",
				Quantity:     1,
				Purpose:      "展示",
				DueAt:        due,
				Status:       domain.Approved,
				CreatedAt:    created,
				DecidedAt:    &decided,
				DecidedBy:    "alice",
				ReplyMessage: "承認します",
			},
		},
		{
			name:    "failure: unknown ID",
			id:      uuid.New(),
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.GetByID(t.Context(), tc.id)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRequestRepositoryCreate(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	now := time.Date(2026, 1, 1, 10, 0, 0, 123456000, jst)

	tests := []struct {
		name     string
		itemID   int
		quantity int
		deleted  bool
		wantErr  error
	}{
		{
			name:     "success: create request",
			itemID:   1,
			quantity: 2,
		},
		{
			name:     "failure: missing ownership",
			itemID:   9,
			quantity: 1,
			wantErr:  domain.ErrNotFound,
		},
		{
			name:     "failure: deleted item",
			itemID:   1,
			quantity: 1,
			deleted:  true,
			wantErr:  domain.ErrNotFound,
		},
		{
			name:     "failure: quantity overflow",
			itemID:   1,
			quantity: math.MaxInt32 + 1,
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:    "failure: zero quantity",
			itemID:  1,
			wantErr: domain.ErrInvalidQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewRequestRepository(db)

			_, err := db.ExecContext(ctx, `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at)
                VALUES (1, '本', '', '', NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 3, 'approval_required', '')`)
			require.NoError(t, err)

			if tc.deleted {
				_, err = db.ExecContext(ctx, "UPDATE items SET deleted_at = NOW() WHERE id = 1")
				require.NoError(t, err)
			}

			input := domain.TransactionRequest{
				ID: uuid.New(),
				OwnershipKey: domain.OwnershipKey{
					ItemID:    tc.itemID,
					OwnerKind: domain.OwnerGroup,
					OwnerID:   "alice",
				},
				BorrowerID:       "bob",
				Quantity:         tc.quantity,
				Purpose:          "読書",
				DueAt:            now.Add(time.Hour),
				BorrowInClubRoom: true,
				Status:           domain.Pending,
				CreatedAt:        now,
			}

			var got *domain.TransactionRequest
			err = NewTxManager(db, newRequestForTest).WithinTx(ctx, func(txRepo domain.RequestRepository) error {
				var err error
				got, err = txRepo.Create(ctx, &input)
				return err
			})
			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.Nil(t, got)
				_, err = repo.GetByID(ctx, input.ID)
				require.ErrorIs(t, err, domain.ErrNotFound)
				return
			}

			assert.Equal(t, &input, got)
		})
	}
}

func TestRequestRepositorySave(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, jst)

	tests := []struct {
		name    string
		status  domain.RequestStatus
		repeat  bool
		wantErr error
	}{
		{
			name:   "success: approve",
			status: domain.Approved,
		},
		{
			name:   "success: reject",
			status: domain.Rejected,
		},
		{
			name:   "success: cancel",
			status: domain.Cancelled,
		},
		{
			name:    "failure: approve cancelled request",
			status:  domain.Approved,
			repeat:  true,
			wantErr: domain.ErrInvalidState,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewRequestRepository(db)

			_, err := db.ExecContext(ctx, `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at)
                VALUES (1, '本', '', '', NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 3, 'approval_required', '')`)
			require.NoError(t, err)

			key := domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			}
			original, err := domain.NewTransactionRequest(key, "bob", 2, "読書", now.Add(time.Hour), true, now)
			require.NoError(t, err)
			err = NewTxManager(db, newRequestForTest).WithinTx(ctx, func(txRepo domain.RequestRepository) error {
				_, err := txRepo.Create(ctx, &original)
				return err
			})
			require.NoError(t, err)

			var next domain.TransactionRequest
			switch tc.status {
			case domain.Approved:
				next, _, err = original.Approve("alice", "了解", now.Add(time.Minute))
			case domain.Rejected:
				next, err = original.Reject("alice", "不可", now.Add(time.Minute))
			case domain.Cancelled:
				next, err = original.Cancel("bob", now.Add(time.Minute))
			}
			require.NoError(t, err)

			want := next
			if tc.repeat {
				first, err := original.Cancel("bob", now.Add(time.Second))
				require.NoError(t, err)
				require.NoError(t, repo.Save(ctx, &first))
				want = first
			}

			err = repo.Save(ctx, &next)
			require.ErrorIs(t, err, tc.wantErr)

			_, err = db.ExecContext(ctx, "UPDATE items SET deleted_at = NOW() WHERE id = 1")
			require.NoError(t, err)

			got, err := repo.GetByID(ctx, original.ID)
			require.NoError(t, err)
			assert.Equal(t, &want, got)
		})
	}
}

func TestRequestRepositoryList(t *testing.T) {
	db := setupTestDB(t)
	ctx := t.Context()
	repo := NewRequestRepository(db)

	_, err := db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at)
        VALUES (1, '本', '', '', NOW(), NOW()), (2, '備品', '', '', NOW(), NOW())`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
        VALUES (1, 'user', 'alice', 3, 'immediate', ''),
               (1, 'group', 'alice', 3, 'approval_required', ''),
               (2, 'user', 'bob', 3, 'immediate', '')`)
	require.NoError(t, err)

	first := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	second := uuid.MustParse("00000000-0000-4000-8000-000000000002")
	third := uuid.MustParse("00000000-0000-4000-8000-000000000003")

	_, err = db.ExecContext(ctx, `
        INSERT INTO transaction_requests (
            id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose, due_at, borrow_in_club_room,
            status, created_at, decided_at, decided_by, reply_message
        ) VALUES
            (?, 1, 'user', 'alice', 'bob', 2, '', '2026-02-01', false, 'pending', '2026-01-01', NULL, NULL, ''),
            (?, 1, 'group', 'alice', 'eve', 1, '', '2026-02-01', false, 'cancelled', '2026-01-02', '2026-01-03', 'eve', ''),
            (?, 2, 'user', 'bob', 'eve', 3, '', '2026-02-01', false, 'rejected', '2026-01-02', '2026-01-04', 'bob', '')`, first, second, third)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, "UPDATE items SET deleted_at = NOW() WHERE id = 2")
	require.NoError(t, err)

	tests := []struct {
		name  string
		query domain.TransactionRequestQuery
		want  []uuid.UUID
	}{
		{
			name: "success: include deleted item history in stable order",
			want: []uuid.UUID{second, third, first},
		},
		{
			name:  "success: item",
			query: domain.TransactionRequestQuery{ItemID: new(1)},
			want:  []uuid.UUID{second, first},
		},
		{
			name:  "success: owner kind",
			query: domain.TransactionRequestQuery{OwnerKind: new(domain.OwnerUser)},
			want:  []uuid.UUID{third, first},
		},
		{
			name:  "success: owner ID",
			query: domain.TransactionRequestQuery{OwnerID: new("alice")},
			want:  []uuid.UUID{second, first},
		},
		{
			name:  "success: borrower",
			query: domain.TransactionRequestQuery{BorrowerID: new("eve")},
			want:  []uuid.UUID{second, third},
		},
		{
			name:  "success: cancelled",
			query: domain.TransactionRequestQuery{Status: new(domain.Cancelled)},
			want:  []uuid.UUID{second},
		},
		{
			name: "success: combined filters",
			query: domain.TransactionRequestQuery{
				ItemID:     new(1),
				OwnerKind:  new(domain.OwnerUser),
				OwnerID:    new("alice"),
				BorrowerID: new("bob"),
				Status:     new(domain.Pending),
			},
			want: []uuid.UUID{first},
		},
		{
			name:  "success: empty",
			query: domain.TransactionRequestQuery{ItemID: new(2), Status: new(domain.Pending)},
			want:  []uuid.UUID{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.List(t.Context(), tc.query)
			require.NoError(t, err)
			require.NotNil(t, got)
			ids := make([]uuid.UUID, 0, len(got))
			for _, row := range got {
				ids = append(ids, row.ID)
			}
			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestRequestRepositoryHasPending(t *testing.T) {
	ctx := t.Context()
	db := setupTestDB(t)
	repo := NewRequestRepository(db)

	_, err := db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at)
        VALUES (1, '本', '', '', NOW(), NOW()), (2, '備品', '', '', NOW(), NOW())`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
        VALUES (1, 'user', 'alice', 3, 'immediate', ''),
               (1, 'group', 'alice', 3, 'approval_required', ''),
               (1, 'group', 'team', 3, 'approval_required', ''),
               (2, 'group', 'alice', 3, 'approval_required', '')`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO transaction_requests (
            id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose, due_at, borrow_in_club_room,
            status, created_at, decided_at, decided_by, reply_message
        ) VALUES
            (UUID(), 1, 'group', 'alice', 'bob', 2, '', '2026-02-01', false, 'pending', '2026-01-01', NULL, NULL, ''),
            (UUID(), 1, 'user', 'alice', 'eve', 2, '', '2026-02-01', false, 'cancelled', '2026-01-01', '2026-01-04', 'eve', '')`)
	require.NoError(t, err)

	tests := []struct {
		name string
		key  domain.OwnershipKey
		want bool
	}{
		{
			name: "success: pending request",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			},
			want: true,
		},
		{
			name: "success: ignore cancelled request for user with same ID",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			},
			want: false,
		},
		{
			name: "success: different owner ID",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "team",
			},
			want: false,
		},
		{
			name: "success: same owner on another item",
			key: domain.OwnershipKey{
				ItemID:    2,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.HasPending(t.Context(), tc.key)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
