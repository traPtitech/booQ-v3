package usecase_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestBorrow(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}
	errSum := errors.New("sum failed")
	errSave := errors.New("save failed")
	errBegin := errors.New("begin failed")
	errCommit := errors.New("commit failed")

	tests := []struct {
		name      string
		beginErr  error
		commitErr error
		quantity  int
		dueIn     time.Duration
		policy    domain.LendingPolicy
		getErr    error
		borrowed  *int
		sumErr    error
		saveErr   error
		wantErr   error
	}{
		{
			name:     "success: borrow available items",
			quantity: 1,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
		},
		{
			name:     "success: exactly the remaining quantity",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
		},
		{
			name:     "failure: ownership not found",
			quantity: 2,
			dueIn:    time.Hour,
			getErr:   domain.ErrNotFound,
			wantErr:  domain.ErrNotFound,
		},
		{
			name:     "failure: lending disabled",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Disable,
			wantErr:  domain.ErrLendingDisabled,
		},
		{
			name:     "failure: wrong policy",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			wantErr:  domain.ErrInvalidPolicy,
		},
		{
			name:     "failure: cannot count borrowed items",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
			sumErr:   errSum,
			wantErr:  errSum,
		},
		{
			name:     "failure: invalid quantity",
			quantity: 0,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: insufficient stock",
			quantity: 3,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
			wantErr:  domain.ErrInsufficientQuantity,
		},
		{
			name:     "failure: expired due date",
			quantity: 2,
			dueIn:    -time.Minute,
			policy:   domain.Immediate,
			borrowed: new(1),
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: cannot save",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			borrowed: new(1),
			saveErr:  errSave,
			wantErr:  errSave,
		},
		{
			name:     "failure: cannot begin transaction",
			beginErr: errBegin,
			wantErr:  errBegin,
		},
		{
			name:      "failure: cannot commit transaction",
			quantity:  1,
			dueIn:     time.Hour,
			policy:    domain.Immediate,
			borrowed:  new(1),
			commitErr: errCommit,
			wantErr:   errCommit,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				dueAt := now.Add(tc.dueIn)

				ctrl := gomock.NewController(t)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
				transactions := mock_domain.NewMockTransactionRepository(ctrl)

				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				if tc.beginErr != nil {
					manager.EXPECT().
						WithinTx(t.Context(), gomock.Any()).
						Return(tc.beginErr)
				} else {
					manager.EXPECT().
						WithinTx(t.Context(), gomock.Any()).
						DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
							err := fn(usecase.LendingRepositories{
								Ownership:   ownerships,
								Transaction: transactions,
							})
							if err != nil {
								return err
							}
							return tc.commitErr
						})
				}

				var ownership *domain.Ownership
				if tc.getErr == nil {
					ownership = &domain.Ownership{
						Key:      key,
						Quantity: 3,
						Policy:   tc.policy,
					}
				}

				var lock *gomock.Call
				if tc.beginErr == nil {
					lock = ownerships.EXPECT().
						GetForUpdate(t.Context(), key).
						Return(ownership, tc.getErr)
				}

				if tc.borrowed != nil {
					transactions.EXPECT().
						SumBorrowedQuantity(t.Context(), key).
						After(lock).
						Return(*tc.borrowed, tc.sumErr)
				}

				var want *domain.Transaction
				if tc.wantErr == nil || tc.saveErr != nil || tc.commitErr != nil {
					transactions.EXPECT().
						Create(t.Context(), gomock.Any()).
						DoAndReturn(func(
							_ context.Context,
							saved *domain.Transaction,
						) (*domain.Transaction, error) {
							require.NotNil(t, saved)
							assert.NotEqual(t, uuid.Nil, saved.ID)
							expected := domain.Transaction{
								ID:               saved.ID,
								OwnershipKey:     key,
								BorrowerID:       "alice",
								Quantity:         tc.quantity,
								Purpose:          "読書",
								DueAt:            dueAt,
								BorrowInClubRoom: true,
								Status:           domain.Borrowed,
								CheckedOutAt:     now,
							}
							assert.Equal(t, expected, *saved)
							if tc.saveErr != nil {
								return nil, tc.saveErr
							}

							if tc.commitErr == nil {
								want = &expected
							}
							return saved, nil
						})
				}

				u := usecase.NewTransactionUseCase(manager, nil, nil)
				got, err := u.Borrow(t.Context(), key, "alice", tc.quantity, "読書", dueAt, true)

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, want, got)
			})
		})
	}
}

func TestRequestBorrow(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}
	errSave := errors.New("save failed")

	tests := []struct {
		name     string
		quantity int
		dueIn    time.Duration
		policy   domain.LendingPolicy
		getErr   error
		saveErr  error
		wantErr  error
	}{
		{
			name:     "success: request entire stock without reserving it",
			quantity: 3,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
		},
		{
			name:     "failure: ownership not found",
			quantity: 2,
			dueIn:    time.Hour,
			getErr:   domain.ErrNotFound,
			wantErr:  domain.ErrNotFound,
		},
		{
			name:     "failure: lending disabled",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Disable,
			wantErr:  domain.ErrLendingDisabled,
		},
		{
			name:     "failure: wrong policy",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			wantErr:  domain.ErrInvalidPolicy,
		},
		{
			name:     "failure: invalid quantity",
			quantity: 0,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: exceeds total quantity",
			quantity: 4,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			wantErr:  domain.ErrInsufficientQuantity,
		},
		{
			name:     "failure: expired due date",
			quantity: 2,
			dueIn:    -time.Minute,
			policy:   domain.ApprovalRequired,
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: cannot save",
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			saveErr:  errSave,
			wantErr:  errSave,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				dueAt := now.Add(tc.dueIn)

				ctrl := gomock.NewController(t)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
				requests := mock_domain.NewMockRequestRepository(ctrl)

				var ownership *domain.Ownership
				if tc.getErr == nil {
					ownership = &domain.Ownership{
						Key:      key,
						Quantity: 3,
						Policy:   tc.policy,
					}
				}

				ownerships.EXPECT().
					GetForUpdate(t.Context(), key).
					Return(ownership, tc.getErr)

				var want *domain.TransactionRequest
				if tc.wantErr == nil || tc.saveErr != nil {
					requests.EXPECT().
						Create(t.Context(), gomock.Any()).
						DoAndReturn(func(
							_ context.Context,
							saved *domain.TransactionRequest,
						) (*domain.TransactionRequest, error) {
							require.NotNil(t, saved)
							assert.NotEqual(t, uuid.Nil, saved.ID)
							expected := domain.TransactionRequest{
								ID:               saved.ID,
								OwnershipKey:     key,
								BorrowerID:       "alice",
								Quantity:         tc.quantity,
								Purpose:          "読書",
								DueAt:            dueAt,
								BorrowInClubRoom: true,
								Status:           domain.Pending,
								CreatedAt:        now,
							}
							assert.Equal(t, expected, *saved)
							if tc.saveErr != nil {
								return nil, tc.saveErr
							}

							want = &expected
							return saved, nil
						})
				}

				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				manager.EXPECT().
					WithinTx(t.Context(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
						return fn(usecase.LendingRepositories{
							Ownership: ownerships,
							Request:   requests,
						})
					})

				u := usecase.NewTransactionUseCase(manager, nil, nil)
				got, err := u.RequestBorrow(t.Context(), key, "alice", tc.quantity, "読書", dueAt, true)

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, want, got)
			})
		})
	}
}

func TestApproveRequest(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}
	id := uuid.New()
	errSum := errors.New("sum failed")
	errSave := errors.New("save failed")
	errCreate := errors.New("create failed")

	tests := []struct {
		name       string
		createErr  error
		requestErr error
		status     domain.RequestStatus
		quantity   int
		dueIn      time.Duration
		policy     domain.LendingPolicy
		getErr     error
		borrowed   *int
		sumErr     error
		saveErr    error
		wantErr    error
	}{
		{
			name:     "success: save approval and loan together",
			status:   domain.Pending,
			quantity: 1,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
		},
		{
			name:     "success: exactly the remaining quantity",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
		},
		{
			name:       "failure: request not found",
			requestErr: domain.ErrNotFound,
			wantErr:    domain.ErrNotFound,
		},
		{
			name:     "failure: request already decided",
			status:   domain.Rejected,
			quantity: 2,
			dueIn:    time.Hour,
			wantErr:  domain.ErrInvalidState,
		},
		{
			name:     "failure: ownership not found",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			getErr:   domain.ErrNotFound,
			wantErr:  domain.ErrNotFound,
		},
		{
			name:     "failure: lending disabled",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Disable,
			wantErr:  domain.ErrLendingDisabled,
		},
		{
			name:     "failure: wrong policy",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.Immediate,
			wantErr:  domain.ErrInvalidPolicy,
		},
		{
			name:     "failure: cannot count borrowed items",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			sumErr:   errSum,
			wantErr:  errSum,
		},
		{
			name:     "failure: invalid quantity",
			status:   domain.Pending,
			quantity: 0,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: insufficient stock",
			status:   domain.Pending,
			quantity: 3,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			wantErr:  domain.ErrInsufficientQuantity,
		},
		{
			name:     "failure: expired due date",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    -time.Minute,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			wantErr:  domain.ErrInvalidDueDate,
		},
		{
			name:     "failure: cannot save",
			status:   domain.Pending,
			quantity: 2,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			saveErr:  errSave,
			wantErr:  errSave,
		},
		{
			name:     "failure: request was decided before saving approval",
			status:   domain.Pending,
			quantity: 1,
			dueIn:    time.Hour,
			policy:   domain.ApprovalRequired,
			borrowed: new(1),
			saveErr:  domain.ErrInvalidState,
			wantErr:  domain.ErrInvalidState,
		},
		{
			name:      "failure: cannot create loan after saving approval",
			status:    domain.Pending,
			policy:    domain.ApprovalRequired,
			quantity:  1,
			dueIn:     time.Hour,
			borrowed:  new(1),
			createErr: errCreate,
			wantErr:   errCreate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				dueAt := now.Add(tc.dueIn)

				ctrl := gomock.NewController(t)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
				requests := mock_domain.NewMockRequestRepository(ctrl)
				transactions := mock_domain.NewMockTransactionRepository(ctrl)

				original := domain.TransactionRequest{
					ID:               id,
					OwnershipKey:     key,
					BorrowerID:       "alice",
					Quantity:         tc.quantity,
					Purpose:          "読書",
					DueAt:            dueAt,
					BorrowInClubRoom: true,
					Status:           tc.status,
					CreatedAt:        now.Add(-time.Hour),
				}
				var request *domain.TransactionRequest
				if tc.requestErr == nil {
					request = new(original)
				}
				reader := mock_domain.NewMockRequestRepository(ctrl)
				reader.EXPECT().
					GetByID(t.Context(), id).
					Return(request, tc.requestErr)

				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				var lockOwnership *gomock.Call
				if tc.requestErr == nil && tc.status == domain.Pending {
					manager.EXPECT().
						WithinTx(t.Context(), gomock.Any()).
						DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
							return fn(usecase.LendingRepositories{
								Ownership:   ownerships,
								Request:     requests,
								Transaction: transactions,
							})
						})

					var ownership *domain.Ownership
					if tc.getErr == nil {
						ownership = &domain.Ownership{
							Key:      key,
							Quantity: 3,
							Policy:   tc.policy,
						}
					}

					lockOwnership = ownerships.EXPECT().
						GetForUpdate(t.Context(), key).
						Return(ownership, tc.getErr)
				}

				if tc.borrowed != nil {
					transactions.EXPECT().
						SumBorrowedQuantity(t.Context(), key).
						After(lockOwnership).
						Return(*tc.borrowed, tc.sumErr)
				}

				var want *domain.Transaction
				var save *gomock.Call
				if tc.wantErr == nil || tc.saveErr != nil || tc.createErr != nil {
					approved := original
					approved.Status = domain.Approved
					approved.DecidedAt = &now
					approved.DecidedBy = "bob"
					approved.ReplyMessage = "了解"

					save = requests.EXPECT().
						Save(t.Context(), &approved).
						Return(tc.saveErr)
				}

				if tc.wantErr == nil || tc.createErr != nil {
					transactions.EXPECT().
						Create(t.Context(), gomock.Any()).
						After(save).
						DoAndReturn(func(
							_ context.Context,
							saved *domain.Transaction,
						) (*domain.Transaction, error) {
							require.NotNil(t, saved)
							assert.NotEqual(t, uuid.Nil, saved.ID)
							assert.NotEqual(t, id, saved.ID)
							expected := domain.Transaction{
								ID:               saved.ID,
								OwnershipKey:     key,
								BorrowerID:       "alice",
								Quantity:         tc.quantity,
								Purpose:          "読書",
								DueAt:            dueAt,
								BorrowInClubRoom: true,
								RequestID:        &id,
								Status:           domain.Borrowed,
								CheckedOutAt:     now,
							}
							assert.Equal(t, expected, *saved)
							if tc.createErr != nil {
								return nil, tc.createErr
							}

							want = &expected
							return saved, nil
						})
				}

				u := usecase.NewTransactionUseCase(manager, reader, nil)
				got, err := u.ApproveRequest(t.Context(), "bob", id, "了解")

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, want, got)
				if request != nil {
					assert.Equal(t, original, *request)
				}
			})
		})
	}
}

func TestRejectRequest(t *testing.T) {
	id := uuid.New()
	errSave := errors.New("save failed")

	tests := []struct {
		name    string
		status  domain.RequestStatus
		getErr  error
		saveErr error
		wantErr error
	}{
		{
			name:   "success: reject request with reply",
			status: domain.Pending,
		},
		{
			name:    "failure: not found",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: already approved",
			status:  domain.Approved,
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: cannot save",
			status:  domain.Pending,
			saveErr: errSave,
			wantErr: errSave,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				requests := mock_domain.NewMockRequestRepository(gomock.NewController(t))
				original := domain.TransactionRequest{
					ID:         id,
					BorrowerID: "alice",
					Quantity:   2,
					DueAt:      now.Add(-time.Hour),
					Status:     tc.status,
					CreatedAt:  now.Add(-2 * time.Hour),
				}
				var current *domain.TransactionRequest
				if tc.getErr == nil {
					current = new(original)
				}

				requests.EXPECT().
					GetByID(t.Context(), id).
					Return(current, tc.getErr)

				var want *domain.TransactionRequest
				if tc.wantErr == nil || tc.saveErr != nil {
					next := original
					next.Status = domain.Rejected
					next.DecidedAt = &now
					next.DecidedBy = "bob"
					next.ReplyMessage = "貸出中です"

					requests.EXPECT().
						Save(t.Context(), &next).
						Return(tc.saveErr)
					if tc.saveErr == nil {
						want = &next
					}
				}

				u := usecase.NewTransactionUseCase(nil, requests, nil)
				got, err := u.RejectRequest(t.Context(), "bob", id, "貸出中です")

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, want, got)
				if current != nil {
					assert.Equal(t, original, *current)
				}
			})
		})
	}
}

func TestCancelRequest(t *testing.T) {
	id := uuid.New()
	errSave := errors.New("save failed")

	tests := []struct {
		name    string
		status  domain.RequestStatus
		getErr  error
		saveErr error
		wantErr error
	}{
		{
			name:   "success: cancel pending request",
			status: domain.Pending,
		},
		{
			name:    "failure: not found",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: already approved",
			status:  domain.Approved,
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: cannot save",
			status:  domain.Pending,
			saveErr: errSave,
			wantErr: errSave,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				requests := mock_domain.NewMockRequestRepository(gomock.NewController(t))
				original := domain.TransactionRequest{
					ID:         id,
					BorrowerID: "alice",
					Quantity:   2,
					DueAt:      now.Add(-time.Hour),
					Status:     tc.status,
					CreatedAt:  now.Add(-2 * time.Hour),
				}
				var current *domain.TransactionRequest
				if tc.getErr == nil {
					current = new(original)
				}

				requests.EXPECT().
					GetByID(t.Context(), id).
					Return(current, tc.getErr)

				if tc.wantErr == nil || tc.saveErr != nil {
					next := original
					next.Status = domain.Cancelled
					next.DecidedAt = &now
					next.DecidedBy = "alice"

					requests.EXPECT().
						Save(t.Context(), &next).
						Return(tc.saveErr)
				}

				u := usecase.NewTransactionUseCase(nil, requests, nil)
				err := u.CancelRequest(t.Context(), "alice", id)

				require.ErrorIs(t, err, tc.wantErr)
				if current != nil {
					assert.Equal(t, original, *current)
				}
			})
		})
	}
}

func TestReturn(t *testing.T) {
	id := uuid.New()
	errSave := errors.New("save failed")

	tests := []struct {
		name    string
		status  domain.TransactionStatus
		getErr  error
		saveErr error
		wantErr error
	}{
		{
			name:   "success: return overdue loan",
			status: domain.Borrowed,
		},
		{
			name:    "failure: not found",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: already returned",
			status:  domain.Returned,
			wantErr: domain.ErrInvalidState,
		},
		{
			name:    "failure: cannot save",
			status:  domain.Borrowed,
			saveErr: errSave,
			wantErr: errSave,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				now := time.Now()
				transactions := mock_domain.NewMockTransactionRepository(gomock.NewController(t))
				original := domain.Transaction{
					ID:           id,
					BorrowerID:   "alice",
					Quantity:     2,
					DueAt:        now.Add(-time.Hour),
					Status:       tc.status,
					CheckedOutAt: now.Add(-2 * time.Hour),
				}
				var current *domain.Transaction
				if tc.getErr == nil {
					current = new(original)
				}

				transactions.EXPECT().
					GetByID(t.Context(), id).
					Return(current, tc.getErr)

				var want *domain.Transaction
				if tc.wantErr == nil || tc.saveErr != nil {
					next := original
					next.Status = domain.Returned
					next.ReturnedAt = &now
					next.ReturnMessage = "返却しました"

					transactions.EXPECT().
						Save(t.Context(), &next).
						Return(tc.saveErr)
					if tc.saveErr == nil {
						want = &next
					}
				}

				u := usecase.NewTransactionUseCase(nil, nil, transactions)
				got, err := u.Return(t.Context(), id, "返却しました")

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, want, got)
				if current != nil {
					assert.Equal(t, original, *current)
				}
			})
		})
	}
}

func TestListTransactions(t *testing.T) {
	id := uuid.New()
	errList := errors.New("list failed")
	tests := []struct {
		name    string
		itemID  *int
		want    []*domain.Transaction
		repoErr error
		wantErr error
	}{
		{
			name: "success: no filters",
			want: []*domain.Transaction{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Returned,
				},
			},
		},
		{
			name:   "success: item",
			itemID: new(7),
			want: []*domain.Transaction{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Returned,
				},
			},
		},
		{
			name:   "success: no results",
			itemID: new(2),
			want:   []*domain.Transaction{},
		},
		{
			name:    "failure: invalid item ID",
			itemID:  new(-1),
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name:    "failure: repository error",
			repoErr: errList,
			wantErr: errList,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			transactions := mock_domain.NewMockTransactionRepository(gomock.NewController(t))

			if tc.wantErr == nil || tc.repoErr != nil {
				transactions.EXPECT().
					List(t.Context(), tc.itemID).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewTransactionUseCase(nil, nil, transactions)
			got, err := u.ListTransactions(t.Context(), tc.itemID)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestListBorrowRequests(t *testing.T) {
	id := uuid.New()
	errList := errors.New("list failed")
	tests := []struct {
		name    string
		query   domain.TransactionRequestQuery
		want    []*domain.TransactionRequest
		repoErr error
		wantErr error
	}{
		{
			name: "success: no filters",
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: item",
			query: domain.TransactionRequestQuery{
				ItemID: new(7),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: owner kind only",
			query: domain.TransactionRequestQuery{
				OwnerKind: new(domain.OwnerUser),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: owner ID only",
			query: domain.TransactionRequestQuery{
				OwnerID: new("alice"),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: borrower",
			query: domain.TransactionRequestQuery{
				BorrowerID: new("bob"),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: cancelled requests",
			query: domain.TransactionRequestQuery{
				Status: new(domain.Cancelled),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: combined filters",
			query: domain.TransactionRequestQuery{
				ItemID:     new(7),
				OwnerKind:  new(domain.OwnerUser),
				OwnerID:    new("alice"),
				BorrowerID: new("bob"),
				Status:     new(domain.Cancelled),
			},
			want: []*domain.TransactionRequest{
				{
					ID: id,
					OwnershipKey: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerUser,
						OwnerID:   "alice",
					},
					BorrowerID: "bob",
					Status:     domain.Cancelled,
				},
			},
		},
		{
			name: "success: no results",
			query: domain.TransactionRequestQuery{
				ItemID: new(2),
			},
			want: []*domain.TransactionRequest{},
		},
		{
			name: "failure: invalid item ID",
			query: domain.TransactionRequestQuery{
				ItemID: new(0),
			},
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name:    "failure: repository error",
			repoErr: errList,
			wantErr: errList,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requests := mock_domain.NewMockRequestRepository(gomock.NewController(t))

			if tc.wantErr == nil || tc.repoErr != nil {
				requests.EXPECT().
					List(t.Context(), tc.query).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewTransactionUseCase(nil, requests, nil)
			got, err := u.ListBorrowRequests(t.Context(), tc.query)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
