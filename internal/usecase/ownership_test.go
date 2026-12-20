package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	mock_usecase "github.com/traPtitech/booQ-v3/internal/usecase/mock"
	"go.uber.org/mock/gomock"
)

func TestListOwnership(t *testing.T) {
	errList := errors.New("list failed")

	tests := []struct {
		name    string
		itemID  int
		want    []*domain.Ownership
		repoErr error
		wantErr error
	}{
		{
			name:   "success: user and group ownerships",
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
				},
				{
					Key: domain.OwnershipKey{
						ItemID:    1,
						OwnerKind: domain.OwnerGroup,
						OwnerID:   "traP",
					},
					Quantity: 2,
					Policy:   domain.ApprovalRequired,
				},
			},
		},
		{
			name:   "success: no ownerships",
			itemID: 2,
			want:   []*domain.Ownership{},
		},
		{
			name:    "failure: invalid item ID",
			itemID:  0,
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name:    "failure: repository error",
			itemID:  1,
			repoErr: errList,
			wantErr: errList,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			authorizer := mock_usecase.NewMockAuthorizer(ctrl)
			ownerships := mock_domain.NewMockOwnershipRepository(ctrl)
			if tc.itemID > 0 {
				ownerships.EXPECT().
					ListByItemID(t.Context(), tc.itemID).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewOwnershipUseCase(ownerships, nil, authorizer)
			got, err := u.ListOwnership(t.Context(), tc.itemID)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCreateOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	ownership := domain.Ownership{
		Key:      key,
		Quantity: 1,
		Policy:   domain.Immediate,
		Memo:     "本棚",
	}
	errCreate := errors.New("create failed")

	errAuth := errors.New("authorization failed")

	tests := []struct {
		name      string
		authErr   error
		input     domain.Ownership
		itemErr   error
		createErr error
		want      *domain.Ownership
		wantErr   error
	}{
		{
			name:  "success: create ownership",
			input: ownership,
			want:  &ownership,
		},
		{
			name:    "failure: invalid item ID",
			input:   domain.Ownership{},
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name:    "failure: forbidden",
			input:   ownership,
			authErr: domain.ErrForbidden,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: authorization lookup failed",
			input:   ownership,
			authErr: errAuth,
			wantErr: errAuth,
		},
		{
			name:    "failure: missing item",
			input:   ownership,
			itemErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: negative quantity",
			input: domain.Ownership{
				Key:      key,
				Quantity: -1,
				Policy:   domain.Immediate,
			},
			wantErr: domain.ErrInvalidQuantity,
		},
		{
			name:      "failure: cannot save ownership",
			input:     ownership,
			createErr: errCreate,
			wantErr:   errCreate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			authorizer := mock_usecase.NewMockAuthorizer(ctrl)
			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)
			items := mock_domain.NewMockItemRepository(ctrl)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)

			var authorized *gomock.Call
			if tc.input.Key.ItemID > 0 {
				authorized = authorizer.EXPECT().
					RequireOwner(t.Context(), tc.input.Key.Owner()).
					Return(tc.authErr)
			}

			if authorized != nil && tc.authErr == nil {
				manager.EXPECT().
					WithinTx(t.Context(), gomock.Any()).
					After(authorized).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{Item: items, Ownership: ownerships})
					})

				var item *domain.Item
				if tc.itemErr == nil {
					item = &domain.Item{
						ID: tc.input.Key.ItemID,
					}
				}

				items.EXPECT().
					GetByID(t.Context(), tc.input.Key.ItemID).
					Return(item, tc.itemErr)
			}

			if tc.want != nil || tc.createErr != nil {
				ownerships.EXPECT().
					Create(t.Context(), &tc.input).
					Return(tc.want, tc.createErr)
			}

			u := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			got, err := u.CreateOwnership(t.Context(), tc.input)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUpdateOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerGroup,
		OwnerID:   "traP",
	}
	current := domain.Ownership{
		Key:      key,
		Quantity: 3,
		Policy:   domain.Immediate,
		Memo:     "本棚",
	}

	errPending := errors.New("pending check failed")
	errSum := errors.New("sum failed")
	errSave := errors.New("save failed")

	errAuth := errors.New("authorization failed")

	tests := []struct {
		name       string
		authErr    error
		input      domain.Ownership
		getErr     error
		pending    *bool
		pendingErr error
		borrowed   *int
		sumErr     error
		saveErr    error
		want       *domain.Ownership
		wantErr    error
	}{
		{
			name: "success: reduce quantity to borrowed quantity and change memo",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			borrowed: new(2),
			want: &domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
		},
		{
			name: "success: change policy without pending requests",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
			pending:  new(false),
			borrowed: new(0),
			want: &domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
		},
		{
			name:    "failure: forbidden",
			input:   current,
			authErr: domain.ErrForbidden,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: authorization lookup failed",
			input:   current,
			authErr: errAuth,
			wantErr: errAuth,
		},
		{
			name: "failure: missing ownership",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: mismatched item ID",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    2, // 本当は1
					OwnerKind: domain.OwnerGroup,
					OwnerID:   "traP",
				},
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name: "failure: change owner",
			input: domain.Ownership{
				Key: domain.OwnershipKey{
					ItemID:    1,
					OwnerKind: domain.OwnerUser,
					OwnerID:   "alice",
				},
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			wantErr: domain.ErrOwnerChangeNotAllowed,
		},
		{
			name: "failure: negative quantity",
			input: domain.Ownership{
				Key:      key,
				Quantity: -1,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			borrowed: new(0),
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name: "failure: change policy with pending requests",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
			pending: new(true),
			wantErr: domain.ErrOwnershipInUse,
		},
		{
			name: "failure: cannot check pending requests",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
			pending:    new(false),
			pendingErr: errPending,
			wantErr:    errPending,
		},
		{
			name: "failure: quantity below borrowed quantity",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			borrowed: new(3),
			wantErr:  domain.ErrInsufficientQuantity,
		},
		{
			name: "failure: cannot sum borrowed quantity",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			borrowed: new(0),
			sumErr:   errSum,
			wantErr:  errSum,
		},
		{
			name: "failure: cannot save ownership",
			input: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.Immediate,
				Memo:     "倉庫",
			},
			borrowed: new(0),
			saveErr:  errSave,
			wantErr:  errSave,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			authorizer := mock_usecase.NewMockAuthorizer(ctrl)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
			requests := mock_domain.NewMockRequestRepository(ctrl)
			transactions := mock_domain.NewMockTransactionRepository(ctrl)

			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)

			authorized := authorizer.EXPECT().
				RequireOwner(t.Context(), key.Owner()).
				Return(tc.authErr)

			var original *domain.Ownership
			if tc.authErr == nil {
				manager.EXPECT().
					WithinTx(t.Context(), gomock.Any()).
					After(authorized).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{
							Ownership:   ownerships,
							Request:     requests,
							Transaction: transactions,
						})
					})

				if tc.getErr == nil {
					original = new(current)
				}

				ownerships.EXPECT().
					GetForUpdate(t.Context(), key).
					Return(original, tc.getErr)
			}

			if tc.pending != nil {
				requests.EXPECT().
					HasPending(t.Context(), key).
					Return(*tc.pending, tc.pendingErr)
			}

			if tc.borrowed != nil {
				transactions.EXPECT().
					SumBorrowedQuantity(t.Context(), key).
					Return(*tc.borrowed, tc.sumErr)
			}

			if tc.want != nil || tc.saveErr != nil {
				ownerships.EXPECT().
					Save(t.Context(), &tc.input).
					Return(tc.saveErr)
			}

			u := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			got, err := u.UpdateOwnership(t.Context(), key, tc.input)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
			if original != nil {
				assert.Equal(t, current, *original)
			}
		})
	}
}

func TestDeleteOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	ownership := &domain.Ownership{
		Key:      key,
		Quantity: 2,
		Policy:   domain.ApprovalRequired,
	}
	errSum := errors.New("sum failed")
	errPending := errors.New("pending check failed")
	errDelete := errors.New("delete failed")

	errAuth := errors.New("authorization failed")

	tests := []struct {
		name       string
		authErr    error
		getErr     error
		borrowed   *int
		sumErr     error
		pending    *bool
		pendingErr error
		deleteErr  error
		wantErr    error
	}{
		{
			name:     "success: unused ownership",
			borrowed: new(0),
			pending:  new(false),
		},
		{
			name:    "failure: missing ownership",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: forbidden",
			authErr: domain.ErrForbidden,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: authorization lookup failed",
			authErr: errAuth,
			wantErr: errAuth,
		},
		{
			name:     "failure: active loan",
			borrowed: new(1),
			wantErr:  domain.ErrOwnershipInUse,
		},
		{
			name:     "failure: cannot sum borrowed quantity",
			borrowed: new(0),
			sumErr:   errSum,
			wantErr:  errSum,
		},
		{
			name:     "failure: pending request",
			borrowed: new(0),
			pending:  new(true),
			wantErr:  domain.ErrOwnershipInUse,
		},
		{
			name:       "failure: cannot check pending requests",
			borrowed:   new(0),
			pending:    new(false),
			pendingErr: errPending,
			wantErr:    errPending,
		},
		{
			name:      "failure: cannot delete ownership",
			borrowed:  new(0),
			pending:   new(false),
			deleteErr: errDelete,
			wantErr:   errDelete,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			authorizer := mock_usecase.NewMockAuthorizer(ctrl)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
			requests := mock_domain.NewMockRequestRepository(ctrl)
			transactions := mock_domain.NewMockTransactionRepository(ctrl)

			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)

			authorized := authorizer.EXPECT().
				RequireOwner(t.Context(), key.Owner()).
				Return(tc.authErr)

			if tc.authErr == nil {
				manager.EXPECT().
					WithinTx(t.Context(), gomock.Any()).
					After(authorized).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{
							Ownership:   ownerships,
							Request:     requests,
							Transaction: transactions,
						})
					})

				var current *domain.Ownership
				if tc.getErr == nil {
					current = ownership
				}

				ownerships.EXPECT().
					GetForUpdate(t.Context(), key).
					Return(current, tc.getErr)
			}

			if tc.borrowed != nil {
				transactions.EXPECT().
					SumBorrowedQuantity(t.Context(), key).
					Return(*tc.borrowed, tc.sumErr)
			}

			if tc.pending != nil {
				requests.EXPECT().
					HasPending(t.Context(), key).
					Return(*tc.pending, tc.pendingErr)
			}

			if tc.wantErr == nil || tc.deleteErr != nil {
				ownerships.EXPECT().
					Delete(t.Context(), key).
					Return(tc.deleteErr)
			}

			u := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			err := u.DeleteOwnership(t.Context(), key)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
