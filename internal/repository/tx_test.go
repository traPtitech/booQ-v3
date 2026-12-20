package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/usecase"
)

func newLendingRepositoriesForTest(tx *sql.Tx) usecase.LendingRepositories {
	return usecase.LendingRepositories{
		Ownership:   NewTxOwnershipRepository(tx),
		Transaction: NewTransactionRepository(tx),
		Request:     NewRequestRepository(tx),
	}
}

func newOwnershipRepositoriesForTest(tx *sql.Tx) usecase.OwnershipRepositories {
	return usecase.OwnershipRepositories{
		Item:        NewItemRepository(tx),
		Ownership:   NewTxOwnershipRepository(tx),
		Transaction: NewTransactionRepository(tx),
		Request:     NewRequestRepository(tx),
	}
}

func TestTxManagerWithinTx(t *testing.T) {
	tests := []struct {
		name       string
		failInsert bool
	}{
		{
			name: "success: commit approval and loan",
		},
		{
			name:       "failure: roll back approval when loan insert fails",
			failInsert: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)

			_, err := db.ExecContext(ctx, `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at)
                VALUES (1, '本', '', '', NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'group', 'alice', 3, 'approval_required', '')`)
			require.NoError(t, err)

			requests := NewRequestRepository(db)
			loans := NewTransactionRepository(db)
			manager := NewTxManager(db, newLendingRepositoriesForTest)
			key := domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "alice",
			}
			now := time.Now()
			request, err := domain.NewTransactionRequest(key, "bob", 1, "読書", now.Add(time.Hour), true, now)
			require.NoError(t, err)
			err = manager.WithinTx(ctx, func(repos usecase.LendingRepositories) error {
				_, err := repos.Request.Create(ctx, &request)
				return err
			})
			require.NoError(t, err)

			approved, loan, err := request.Approve("alice", "承認", now)
			require.NoError(t, err)
			if tc.failInsert {
				// 存在しない申請を参照させ、貸出の INSERT で外部キー制約違反を起こす。
				loan.RequestID = new(uuid.New())
			}

			err = manager.WithinTx(ctx, func(repos usecase.LendingRepositories) error {
				if _, err := repos.Ownership.GetForUpdate(ctx, key); err != nil {
					return err
				}
				if err := repos.Request.Save(ctx, &approved); err != nil {
					return err
				}
				_, err := repos.Transaction.Create(ctx, &loan)
				return err
			})
			if tc.failInsert {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			saved, err := requests.GetByID(ctx, request.ID)
			require.NoError(t, err)
			got, err := loans.GetByID(ctx, loan.ID)
			if tc.failInsert {
				assert.Equal(t, domain.Pending, saved.Status)
				require.ErrorIs(t, err, domain.ErrNotFound)
			} else {
				assert.Equal(t, domain.Approved, saved.Status)
				require.NoError(t, err)
				assert.Equal(t, &request.ID, got.RequestID)
			}
		})
	}
}

func TestTxManagerWithinReadOnlyTx(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	db := setupTestDB(t)
	manager := NewTxManager(db, newItemForTest)

	_, err := db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at)
        VALUES (1, '本', '', '', NOW(), NOW())`)
	require.NoError(t, err)

	var before, after *domain.ItemDetail
	err = manager.WithinReadOnlyTx(ctx, func(items domain.ItemRepository) error {
		var err error
		before, err = items.GetDetailByID(ctx, 1)
		if err != nil {
			return err
		}

		// 別の接続でタグを追加しても、同じトランザクション内では追加前の状態が見える。
		if _, err := db.ExecContext(ctx, "INSERT INTO tags (item_id, name) VALUES (1, '新着')"); err != nil {
			return err
		}

		after, err = items.GetDetailByID(ctx, 1)
		return err
	})
	require.NoError(t, err)
	assert.Equal(t, before, after)

	current, err := usecase.NewItemUseCase(manager).GetItemDetailByID(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"新着"}, current.Item.Tags)
}

func TestTxManagerReadOnlyRejectsWrite(t *testing.T) {
	ctx := t.Context()
	db := setupTestDB(t)
	manager := NewTxManager(db, newItemForTest)

	var writeErr error
	err := manager.WithinReadOnlyTx(ctx, func(items domain.ItemRepository) error {
		_, writeErr = items.Create(ctx, domain.Item{Name: "本"})
		return writeErr
	})
	require.Error(t, writeErr)
	require.ErrorIs(t, err, writeErr)

	var count int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count)
	require.NoError(t, err)
	assert.Zero(t, count)
}

// 貸出-貸出競合のテスト
func TestConcurrentBorrow(t *testing.T) {
	tests := []struct {
		name   string
		policy domain.LendingPolicy
	}{
		{
			name:   "success: only one direct loan",
			policy: domain.Immediate,
		},
		{
			name:   "success: only one of two requests approved",
			policy: domain.ApprovalRequired,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			db := setupTestDB(t)

			_, err := db.ExecContext(ctx, `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at)
                VALUES (1, '本', '', '', NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'user', 'alice', 1, ?, '')`, tc.policy)
			require.NoError(t, err)

			key := domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			}
			requests := NewRequestRepository(db)
			loans := NewTransactionRepository(db)
			borrowerCtx := auth.WithUserID(ctx, "bob")
			ownerCtx := auth.WithUserID(ctx, "alice")
			uc := usecase.NewTransactionUseCase(
				NewTxManager(db, newLendingRepositoriesForTest),
				requests,
				loans,
				usecase.NewAuthorizer(NewGroupRepository(db)),
			)
			due := time.Now().Add(time.Hour)
			var ids [2]uuid.UUID
			if tc.policy == domain.ApprovalRequired {
				for i := range ids {
					request, err := uc.RequestBorrow(borrowerCtx, key, 1, "読書", due, false)
					require.NoError(t, err)
					ids[i] = request.ID
				}
			}

			start := make(chan struct{})
			results := make(chan error, 2)
			for _, id := range ids {
				go func() {
					<-start
					var err error
					if tc.policy == domain.ApprovalRequired {
						_, err = uc.ApproveRequest(ownerCtx, id, "")
					} else {
						_, err = uc.Borrow(borrowerCtx, key, 1, "読書", due, false)
					}
					results <- err
				}()
			}
			close(start)
			assert.ElementsMatch(t, []error{nil, domain.ErrInsufficientQuantity}, []error{<-results, <-results})

			borrowed, err := loans.SumBorrowedQuantity(ctx, key)
			require.NoError(t, err)
			assert.Equal(t, 1, borrowed)
			if tc.policy == domain.ApprovalRequired {
				rows, err := requests.List(ctx, domain.TransactionRequestQuery{})
				require.NoError(t, err)
				require.Len(t, rows, 2)
				assert.ElementsMatch(t, []domain.RequestStatus{domain.Approved, domain.Pending}, []domain.RequestStatus{rows[0].Status, rows[1].Status})
			}
		})
	}
}

// 同一リクエストに対して、承認/却下などが競合した場合
func TestConcurrentRequestDecision(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	db := setupTestDB(t)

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
	_, err = NewGroupRepository(db).Create(ctx, &domain.Group{
		ID:       key.OwnerID,
		AdminIDs: []string{"alice"},
	})
	require.NoError(t, err)

	requests := NewRequestRepository(db)
	loans := NewTransactionRepository(db)
	borrowerCtx := auth.WithUserID(ctx, "bob")
	ownerCtx := auth.WithUserID(ctx, "alice")
	uc := usecase.NewTransactionUseCase(
		NewTxManager(db, newLendingRepositoriesForTest),
		requests,
		loans,
		usecase.NewAuthorizer(NewGroupRepository(db)),
	)
	request, err := uc.RequestBorrow(borrowerCtx, key, 1, "読書", time.Now().Add(time.Hour), false)
	require.NoError(t, err)

	actions := map[domain.RequestStatus]func() error{
		domain.Approved: func() error {
			_, err := uc.ApproveRequest(ownerCtx, request.ID, "")
			return err
		},
		domain.Cancelled: func() error {
			return uc.CancelRequest(borrowerCtx, request.ID)
		},
		domain.Rejected: func() error {
			_, err := uc.RejectRequest(ownerCtx, request.ID, "不可")
			return err
		},
	}

	type result struct {
		status domain.RequestStatus
		err    error
	}
	start := make(chan struct{})
	results := make(chan result, len(actions))
	for status, action := range actions {
		go func() {
			<-start
			results <- result{status, action()}
		}()
	}
	close(start)
	var winners []domain.RequestStatus
	for range actions {
		res := <-results
		if res.err == nil {
			winners = append(winners, res.status)
		} else {
			assert.ErrorIs(t, res.err, domain.ErrInvalidState)
		}
	}

	saved, err := requests.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Equal(t, []domain.RequestStatus{saved.Status}, winners)
	rows, err := loans.List(ctx, nil)
	require.NoError(t, err)
	if saved.Status == domain.Approved {
		require.Len(t, rows, 1)
		assert.Equal(t, &request.ID, rows[0].RequestID)
	} else {
		assert.Empty(t, rows)
	}
}

// ownershipの変更と貸出/承認が競合した場合
func TestConcurrentOwnershipChange(t *testing.T) {
	tests := []struct {
		name         string
		policy       domain.LendingPolicy
		deleteItem   bool
		changePolicy bool
	}{
		{
			name:   "success: borrow or reduce quantity",
			policy: domain.Immediate,
		},
		{
			name:   "success: approve or reduce quantity",
			policy: domain.ApprovalRequired,
		},
		{
			name:         "success: request or disable lending",
			policy:       domain.ApprovalRequired,
			changePolicy: true,
		},
		{
			name:       "success: borrow or delete item",
			policy:     domain.Immediate,
			deleteItem: true,
		},
		{
			name:       "success: request or delete item",
			policy:     domain.ApprovalRequired,
			deleteItem: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			db := setupTestDB(t)

			_, err := db.ExecContext(ctx, `
                INSERT INTO items (id, name, description, img_url, created_at, updated_at)
                VALUES (1, '本', '', '', NOW(), NOW())`)
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
                INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
                VALUES (1, 'user', 'alice', 1, ?, '')`, tc.policy)
			require.NoError(t, err)

			key := domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			}
			manager := NewTxManager(db, newLendingRepositoriesForTest)
			items := usecase.NewItemUseCase(NewTxManager(db, newItemForTest))
			owners := NewOwnershipRepository(db)
			loans := NewTransactionRepository(db)
			requests := NewRequestRepository(db)
			ownershipUC := usecase.NewOwnershipUseCase(
				owners,
				NewTxManager(db, newOwnershipRepositoriesForTest),
				usecase.NewAuthorizer(NewGroupRepository(db)),
			)
			borrowerCtx := auth.WithUserID(ctx, "bob")
			ownerCtx := auth.WithUserID(ctx, "alice")
			lending := usecase.NewTransactionUseCase(
				manager,
				requests,
				loans,
				usecase.NewAuthorizer(NewGroupRepository(db)),
			)
			due := time.Now().Add(time.Hour)

			next := domain.Ownership{Key: key, Policy: tc.policy, Quantity: 0}
			if tc.changePolicy {
				next.Quantity = 1
				next.Policy = domain.Disable
			}

			var requestID uuid.UUID
			if tc.policy == domain.ApprovalRequired && !tc.changePolicy && !tc.deleteItem {
				request, err := lending.RequestBorrow(borrowerCtx, key, 1, "読書", due, false)
				require.NoError(t, err)
				requestID = request.ID
			}

			start := make(chan struct{})
			change := make(chan error, 1)
			borrow := make(chan error, 1)
			go func() {
				<-start
				if tc.deleteItem {
					change <- items.DeleteItem(ctx, key.ItemID)
					return
				}
				_, err := ownershipUC.UpdateOwnership(ownerCtx, key, next)
				change <- err
			}()
			go func() {
				<-start
				var err error
				switch {
				case requestID != uuid.Nil:
					_, err = lending.ApproveRequest(ownerCtx, requestID, "")
				case tc.policy == domain.ApprovalRequired:
					_, err = lending.RequestBorrow(borrowerCtx, key, 1, "読書", due, false)
				default:
					_, err = lending.Borrow(borrowerCtx, key, 1, "読書", due, false)
				}
				borrow <- err
			}()
			close(start)

			changeErr, borrowErr := <-change, <-borrow
			if changeErr == nil {
				switch {
				case tc.deleteItem:
					require.ErrorIs(t, borrowErr, domain.ErrNotFound)
				case tc.changePolicy:
					require.ErrorIs(t, borrowErr, domain.ErrLendingDisabled)
				default:
					require.ErrorIs(t, borrowErr, domain.ErrInsufficientQuantity)
				}
			} else {
				require.NoError(t, borrowErr)
				if tc.deleteItem || tc.changePolicy {
					require.ErrorIs(t, changeErr, domain.ErrOwnershipInUse)
				} else {
					require.ErrorIs(t, changeErr, domain.ErrInsufficientQuantity)
				}
			}

			borrowed, err := loans.SumBorrowedQuantity(ctx, key)
			require.NoError(t, err)
			pending, err := requests.HasPending(ctx, key)
			require.NoError(t, err)
			current, err := owners.Get(ctx, key)
			if tc.deleteItem && changeErr == nil {
				require.ErrorIs(t, err, domain.ErrNotFound)
				assert.Zero(t, borrowed)
				assert.False(t, pending)
				return
			}
			require.NoError(t, err)
			assert.LessOrEqual(t, borrowed, current.Quantity)
			if changeErr == nil {
				assert.Equal(t, &next, current)
			}
			if tc.policy == domain.ApprovalRequired && requestID == uuid.Nil {
				assert.Equal(t, borrowErr == nil, pending)
				if pending {
					assert.Equal(t, domain.ApprovalRequired, current.Policy)
				}
			} else if borrowErr == nil {
				assert.Equal(t, 1, borrowed)
			} else {
				assert.Zero(t, borrowed)
			}
		})
	}
}

func TestConcurrentReturn(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	db := setupTestDB(t)

	_, err := db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at)
        VALUES (1, '本', '', '', NOW(), NOW())`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
        VALUES (1, 'user', 'alice', 3, 'immediate', '')`)
	require.NoError(t, err)

	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	loans := NewTransactionRepository(db)
	borrowerCtx := auth.WithUserID(ctx, "bob")
	uc := usecase.NewTransactionUseCase(
		NewTxManager(db, newLendingRepositoriesForTest),
		NewRequestRepository(db),
		loans,
		usecase.NewAuthorizer(NewGroupRepository(db)),
	)
	loan, err := uc.Borrow(borrowerCtx, key, 1, "読書", time.Now().Add(time.Hour), false)
	require.NoError(t, err)

	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			_, err := uc.Return(borrowerCtx, loan.ID, "返却")
			results <- err
		}()
	}
	close(start)
	assert.ElementsMatch(t, []error{nil, domain.ErrInvalidState}, []error{<-results, <-results})

	saved, err := loans.GetByID(ctx, loan.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.Returned, saved.Status)
	assert.Equal(t, "返却", saved.ReturnMessage)
}

func TestConcurrentOwnershipLocks(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	db := setupTestDB(t)

	_, err := db.ExecContext(ctx, `
        INSERT INTO items (id, name, description, img_url, created_at, updated_at)
        VALUES (1, '本', '', '', NOW(), NOW())`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
        INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
        VALUES (1, 'user', 'alice', 3, 'immediate', ''),
               (1, 'group', 'alice', 3, 'immediate', '')`)
	require.NoError(t, err)

	manager := NewTxManager(db, newLendingRepositoriesForTest)
	loans := NewTransactionRepository(db)
	borrowerCtx := auth.WithUserID(ctx, "bob")
	uc := usecase.NewTransactionUseCase(
		manager,
		NewRequestRepository(db),
		loans,
		usecase.NewAuthorizer(NewGroupRepository(db)),
	)
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	other := key
	other.OwnerKind = domain.OwnerGroup

	// 一方の所有情報をロックしたまま、別の所有者からの貸出が完了することを確認する。
	err = manager.WithinTx(ctx, func(repos usecase.LendingRepositories) error {
		if _, err := repos.Ownership.GetForUpdate(ctx, key); err != nil {
			return err
		}

		result := make(chan error, 1)
		go func() {
			_, err := uc.Borrow(borrowerCtx, other, 1, "読書", time.Now().Add(time.Hour), false)
			result <- err
		}()
		return <-result
	})
	require.NoError(t, err)

	borrowed, err := loans.SumBorrowedQuantity(ctx, other)
	require.NoError(t, err)
	assert.Equal(t, 1, borrowed)
}
