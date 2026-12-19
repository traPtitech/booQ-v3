package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestOwnershipRepositoryGet(t *testing.T) {
	tests := []struct {
		name    string
		key     domain.OwnershipKey
		want    *domain.Ownership
		wantErr error
	}{
		{
			name: "success: user ownership",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			},
			want: &domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 1,
				Policy:   domain.Immediate,
				Memo:     "本棚",
			},
		},
		{
			name: "success: group with the same owner ID",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			},
			want: &domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerGroup,
					OwnerID:   "alice",
				},
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
		},
		{
			name: "failure: missing owner",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "chris",
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: deleted item",
			key: domain.OwnershipKey{
				ItemID:    2,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			},
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOwnershipRepository(setupTestDB(t))

			_, err := db.ExecContext(t.Context(), `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
                VALUES (1, '本', '', '', NOW(), NOW(), NULL),
                       (2, '削除済み', '', '', NOW(), NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 2, 'approval_required', '倉庫'),
                       (2, 'user', 'alice', 1, 'immediate', ''),
                       (1, 'user', 'alice', 1, 'immediate', '本棚')`)
			require.NoError(t, err)

			got, err := repo.Get(t.Context(), tc.key)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnershipRepositoryListByItemID(t *testing.T) {
	tests := []struct {
		name   string
		itemID int
		want   []*domain.Ownership
	}{
		{
			name:   "success: only requested item ordered by owner kind and ID",
			itemID: 1,
			want: []*domain.Ownership{
				{
					Key: domain.OwnershipKey{
						ItemID:    1,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					Quantity: 1,
					Policy:   domain.Immediate,
					Memo:     "本棚",
				},
				{
					Key: domain.OwnershipKey{
						ItemID:    1,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "bob",
					},
					Quantity: 0,
					Policy:   domain.Disable,
				},
				{
					Key: domain.OwnershipKey{
						ItemID:    1,
						OwnerKind: domain.OwnerGroup,
						OwnerID:   "alice",
					},
					Quantity: 2,
					Policy:   domain.ApprovalRequired,
					Memo:     "倉庫",
				},
			},
		},
		{
			name:   "success: deleted item",
			itemID: 2,
			want:   []*domain.Ownership{},
		},
		{
			name:   "success: no ownerships",
			itemID: 3,
			want:   []*domain.Ownership{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOwnershipRepository(setupTestDB(t))

			_, err := db.ExecContext(t.Context(), `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
                VALUES (1, '本', '', '', NOW(), NOW(), NULL),
                       (2, '削除済み', '', '', NOW(), NOW(), NOW()),
                       (3, '備品', '', '', NOW(), NOW(), NULL)`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'user', 'bob', 0, 'disable', ''),
                       (1, 'group', 'alice', 2, 'approval_required', '倉庫'),
                       (2, 'user', 'alice', 1, 'immediate', ''),
                       (1, 'user', 'alice', 1, 'immediate', '本棚')`)
			require.NoError(t, err)

			got, err := repo.ListByItemID(t.Context(), tc.itemID)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnershipRepositoryCreate(t *testing.T) {
	tests := []struct {
		name    string
		input   domain.Ownership
		wantErr error
	}{
		{
			name: "success: create user ownership",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "chris",
				},
				Quantity: 3,
				Policy:   domain.Immediate,
				Memo:     "手元",
			},
		},
		{
			name: "success: group with zero quantity",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerGroup,
					OwnerID:   "traP",
				},
				Quantity: 0,
				Policy:   domain.Disable,
			},
		},
		{
			name: "failure: duplicate ownership",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 4,
				Policy:   domain.Disable,
			},
			wantErr: domain.ErrOwnershipAlreadyExists,
		},
		{
			name: "failure: missing item",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    4,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 1,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: deleted item",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    2,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "chris",
				},
				Quantity: 1,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: quantity exceeds database range",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "chris",
				},
				Quantity: 1 << 32,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrInvalidQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOwnershipRepository(setupTestDB(t))

			_, err := db.ExecContext(t.Context(), `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
                VALUES (1, '本', '', '', NOW(), NOW(), NULL),
                       (2, '削除済み', '', '', NOW(), NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'user', 'alice', 1, 'immediate', '本棚')`)
			require.NoError(t, err)

			var got *domain.Ownership
			err = NewTxManager(db, NewTxOwnershipRepository).WithinTx(t.Context(), func(txRepo domain.TxOwnershipRepository) error {
				var err error
				got, err = txRepo.Create(t.Context(), &tc.input)
				return err
			})

			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr == domain.ErrOwnershipAlreadyExists {
				existing, err := repo.Get(t.Context(), tc.input.Key)
				require.NoError(t, err)
				assert.Equal(t, 1, existing.Quantity)
			}
			if tc.wantErr != nil {
				assert.Nil(t, got)
				return
			}

			assert.Equal(t, &tc.input, got)

			saved, err := repo.Get(t.Context(), tc.input.Key)
			require.NoError(t, err)
			assert.Equal(t, &tc.input, saved)
		})
	}
}

func TestOwnershipRepositorySave(t *testing.T) {
	tests := []struct {
		name    string
		input   domain.Ownership
		wantErr error
	}{
		{
			name: "success: update quantity policy and memo",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 0,
				Policy:   domain.Disable,
				Memo:     "貸出停止",
			},
		},
		{
			name: "success: unchanged settings",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 1,
				Policy:   domain.Immediate,
				Memo:     "本棚",
			},
		},
		{
			name: "failure: missing ownership",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "chris",
				},
				Quantity: 1,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: deleted item",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    2,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 1,
				Policy:   domain.Disable,
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: negative quantity",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: -1,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrInvalidQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOwnershipRepository(setupTestDB(t))

			_, err := db.ExecContext(t.Context(), `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
                VALUES (1, '本', '', '', NOW(), NOW(), NULL),
                       (2, '削除済み', '', '', NOW(), NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 2, 'approval_required', '倉庫'),
                       (2, 'user', 'alice', 1, 'immediate', ''),
                       (1, 'user', 'alice', 1, 'immediate', '本棚')`)
			require.NoError(t, err)

			err = NewTxManager(db, NewTxOwnershipRepository).WithinTx(t.Context(), func(txRepo domain.TxOwnershipRepository) error {
				if _, err := txRepo.GetForUpdate(t.Context(), tc.input.Key); err != nil {
					return err
				}

				return txRepo.Save(t.Context(), &tc.input)
			})
			require.ErrorIs(t, err, tc.wantErr)

			if tc.wantErr == nil {
				saved, err := repo.Get(t.Context(), tc.input.Key)
				require.NoError(t, err)
				assert.Equal(t, &tc.input, saved)
			}

			group, err := repo.Get(t.Context(), domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			})
			require.NoError(t, err)
			assert.Equal(t, 2, group.Quantity)
			assert.Equal(t, domain.ApprovalRequired, group.Policy)
			assert.Equal(t, "倉庫", group.Memo)
		})
	}
}

func TestOwnershipRepositoryDelete(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	tests := []struct {
		name       string
		key        domain.OwnershipKey
		loan       domain.TransactionStatus
		request    domain.RequestStatus
		wantExists bool
		wantErr    error
	}{
		{
			name: "success: delete unused ownership",
			key:  key,
		},
		{
			name: "success: cascade returned direct loan",
			key:  key,
			loan: domain.Returned,
		},
		{
			name:    "success: cascade approved request and linked returned loan",
			key:     key,
			request: domain.Approved,
			loan:    domain.Returned,
		},
		{
			name:    "success: cascade rejected request",
			key:     key,
			request: domain.Rejected,
		},
		{
			name: "failure: missing ownership",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "chris",
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: deleted item",
			key: domain.OwnershipKey{
				ItemID:    2,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			},
			wantErr:    domain.ErrNotFound,
			wantExists: true,
		},
		{
			name:       "failure: active loan",
			key:        key,
			loan:       domain.Borrowed,
			wantErr:    domain.ErrOwnershipInUse,
			wantExists: true,
		},
		{
			name:       "failure: pending request",
			key:        key,
			request:    domain.Pending,
			wantErr:    domain.ErrOwnershipInUse,
			wantExists: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setupTestDB(t)

			_, err := db.ExecContext(t.Context(), `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
                VALUES (1, '本', '', '', NOW(), NOW(), NULL),
                       (2, '削除済み', '', '', NOW(), NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 2, 'approval_required', '倉庫'),
                       (2, 'user', 'alice', 1, 'immediate', ''),
                       (1, 'user', 'alice', 1, 'immediate', '本棚')`)
			require.NoError(t, err)

			_, err = db.ExecContext(t.Context(), `
                INSERT INTO transaction_requests (
                    id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
                    due_at, borrow_in_club_room, status, created_at, reply_message
                ) VALUES (
                    'other', 1, 'group', 'alice', 'bob', 1, '読書',
                    NOW() + INTERVAL 1 DAY, FALSE, 'pending', NOW(), ''
                )`)
			require.NoError(t, err)

			var requestID *string
			if tc.request != "" {
				requestID = new("request")
				_, err = db.ExecContext(t.Context(), `
                    INSERT INTO transaction_requests (
                        id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
                        due_at, borrow_in_club_room, status, created_at, decided_at, decided_by, reply_message
                    ) VALUES (
                        ?, 1, 'user', 'alice', 'bob', 1, '読書',
                        NOW() + INTERVAL 1 DAY, FALSE, ?, NOW(),
                        IF(?, NULL, NOW()), IF(?, NULL, 'alice'), ''
                    )`, requestID, tc.request, tc.request == domain.Pending, tc.request == domain.Pending)
				require.NoError(t, err)
			}

			if tc.loan != "" {
				_, err = db.ExecContext(t.Context(), `
                    INSERT INTO transactions (
                        id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
                        due_at, borrow_in_club_room, request_id, status, checked_out_at, returned_at, return_message
                    ) VALUES (
                        'loan', 1, 'user', 'alice', 'bob', 1, '読書',
                        NOW() + INTERVAL 1 DAY, FALSE, ?, ?, NOW(), IF(?, NOW(), NULL), ''
                    )`, requestID, tc.loan, tc.loan == domain.Returned)
				require.NoError(t, err)
			}

			err = NewTxManager(db, NewTxOwnershipRepository).WithinTx(t.Context(), func(txRepo domain.TxOwnershipRepository) error {
				if _, err := txRepo.GetForUpdate(t.Context(), tc.key); err != nil {
					return err
				}

				return txRepo.Delete(t.Context(), tc.key)
			})
			require.ErrorIs(t, err, tc.wantErr)

			var exists, loan, request, other bool
			err = db.QueryRowContext(t.Context(), `
                SELECT
                    EXISTS (SELECT 1 FROM ownerships WHERE item_id = ? AND owner_kind = ? AND owner_id = ?),
                    EXISTS (SELECT 1 FROM transactions WHERE id = 'loan'),
                    EXISTS (SELECT 1 FROM transaction_requests WHERE id = 'request'),
                    EXISTS (SELECT 1 FROM transaction_requests WHERE id = 'other')`,
				tc.key.ItemID, tc.key.OwnerKind, tc.key.OwnerID,
			).Scan(&exists, &loan, &request, &other)
			require.NoError(t, err)

			assert.Equal(t, tc.wantExists, exists)
			assert.Equal(t, tc.wantErr != nil && tc.loan != "", loan)
			assert.Equal(t, tc.wantErr != nil && tc.request != "", request)
			assert.True(t, other)
		})
	}
}
