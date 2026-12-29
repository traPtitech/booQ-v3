package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/middleware"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestPostOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}

	tests := []struct {
		name       string
		path       string
		body       string
		group      *domain.Group
		groupErr   error
		setup      func(*mock_domain.MockItemRepository, *mock_domain.MockTxOwnershipRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: user with zero quantity and omitted description",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate"
			}`,
			setup: func(
				items *mock_domain.MockItemRepository,
				ownerships *mock_domain.MockTxOwnershipRepository,
			) {
				ownership := domain.Ownership{
					Key:      key,
					Quantity: 0,
					Policy:   domain.Immediate,
				}

				items.EXPECT().
					GetByID(gomock.Any(), 7).
					Return(&domain.Item{
						ID: 7,
					}, nil)

				ownerships.EXPECT().
					Create(gomock.Any(), &ownership).
					Return(&ownership, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate",
				"description": ""
			}`,
		},
		{
			name:  "success: group with approval required",
			group: &domain.Group{ID: "traP", AdminIDs: []string{"alice"}},
			path:  "/items/7/ownerships",
			body: `{
				"itemId": 7,
				"ownerKind": "group",
				"ownerId": "traP",
				"quantity": 2,
				"policy": "approval_required",
				"description": "倉庫"
			}`,
			setup: func(
				items *mock_domain.MockItemRepository,
				ownerships *mock_domain.MockTxOwnershipRepository,
			) {
				ownership := domain.Ownership{
					Key: domain.OwnershipKey{
						ItemID:    7,
						OwnerKind: domain.OwnerGroup,
						OwnerID:   "traP",
					},
					Quantity: 2,
					Policy:   domain.ApprovalRequired,
					Memo:     "倉庫",
				}

				items.EXPECT().
					GetByID(gomock.Any(), 7).
					Return(&domain.Item{
						ID: 7,
					}, nil)

				ownerships.EXPECT().
					Create(gomock.Any(), &ownership).
					Return(&ownership, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"itemId": 7,
				"ownerKind": "group",
				"ownerId": "traP",
				"quantity": 2,
				"policy": "approval_required",
				"description": "倉庫"
			}`,
		},
		{
			name: "failure: another user",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"policy": "immediate"
			}`,
			wantStatus: http.StatusForbidden,
			wantBody:   `{"message": "操作する権限がありません"}`,
		},
		{
			name: "failure: not a group admin",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "group",
				"ownerId": "traP",
				"quantity": 1,
				"policy": "immediate"
			}`,
			group:      &domain.Group{ID: "traP", AdminIDs: []string{"bob"}},
			wantStatus: http.StatusForbidden,
			wantBody:   `{"message": "操作する権限がありません"}`,
		},
		{
			name: "failure: unknown group",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "group",
				"ownerId": "traP",
				"quantity": 1,
				"policy": "immediate"
			}`,
			groupErr:   domain.ErrNotFound,
			wantStatus: http.StatusForbidden,
			wantBody:   `{"message": "操作する権限がありません"}`,
		},
		{
			name: "failure: group lookup failed",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "group",
				"ownerId": "traP",
				"quantity": 1,
				"policy": "immediate"
			}`,
			groupErr:   errors.New("group lookup failed"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"message": "Internal Server Error"}`,
		},
		{
			name: "failure: duplicate ownership",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate"
			}`,
			setup: func(
				items *mock_domain.MockItemRepository,
				ownerships *mock_domain.MockTxOwnershipRepository,
			) {
				ownership := domain.Ownership{
					Key:      key,
					Quantity: 0,
					Policy:   domain.Immediate,
				}

				items.EXPECT().
					GetByID(gomock.Any(), 7).
					Return(&domain.Item{
						ID: 7,
					}, nil)

				ownerships.EXPECT().
					Create(gomock.Any(), &ownership).
					Return(nil, domain.ErrOwnershipAlreadyExists)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "この物品にはすでに同じ所有者が登録されています"}`,
		},
		{
			name: "failure: missing item",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate"
			}`,
			setup: func(
				items *mock_domain.MockItemRepository,
				ownerships *mock_domain.MockTxOwnershipRepository,
			) {
				items.EXPECT().
					GetByID(gomock.Any(), 7).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "failure: negative quantity",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": -1,
				"policy": "immediate"
			}`,
			setup: func(
				items *mock_domain.MockItemRepository,
				ownerships *mock_domain.MockTxOwnershipRepository,
			) {
				items.EXPECT().
					GetByID(gomock.Any(), 7).
					Return(&domain.Item{
						ID: 7,
					}, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "正しい数量を設定してください"}`,
		},
		{
			name: "failure: invalid JSON",
			path: "/items/7/ownerships",
			body: `{`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "リクエストボディが不正です"}`,
		},
		{
			name: "failure: mismatched item ID",
			path: "/items/7/ownerships",
			body: `{
				"itemId": 8,
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate"
			}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "itemIdが違います"}`,
		},
		{
			name: "failure: missing ownerKind",
			path: "/items/7/ownerships",
			body: `{"ownerId": "alice", "quantity": 0, "policy": "immediate"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なownerKindです"}`,
		},
		{
			name: "failure: missing ownerId",
			path: "/items/7/ownerships",
			body: `{"ownerKind": "user", "quantity": 0, "policy": "immediate"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "ownerIdは必須です"}`,
		},
		{
			name: "failure: missing quantity",
			path: "/items/7/ownerships",
			body: `{"ownerKind": "user", "ownerId": "alice", "policy": "immediate"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "quantityは必須です"}`,
		},
		{
			name: "failure: missing policy",
			path: "/items/7/ownerships",
			body: `{"ownerKind": "user", "ownerId": "alice", "quantity": 0}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "policyは必須です"}`,
		},
		{
			name: "failure: unknown owner kind",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "other",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "immediate"
			}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なownerKindです"}`,
		},
		{
			name: "failure: unknown policy",
			path: "/items/7/ownerships",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 0,
				"policy": "unknown"
			}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なpolicyです"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)
			items := mock_domain.NewMockItemRepository(ctrl)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{Item: items, Ownership: ownerships})
					})

				tc.setup(items, ownerships)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			groups := mock_domain.NewMockGroupRepository(ctrl)
			if tc.group != nil || tc.groupErr != nil {
				groups.EXPECT().
					GetByID(gomock.Any(), "traP").
					Return(tc.group, tc.groupErr)
			}

			authorizer := usecase.NewAuthorizer(groups)
			ownershipUC := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			h := NewHandler(nil, ownershipUC, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-Forwarded-User", "alice")
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}

func TestPatchOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	current := &domain.Ownership{
		Key:      key,
		Quantity: 3,
		Policy:   domain.Immediate,
		Memo:     "本棚",
	}

	tests := []struct {
		name       string
		path       string
		body       string
		setup      func(*mock_domain.MockTxOwnershipRepository, *mock_domain.MockRequestRepository, *mock_domain.MockTransactionRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: use query owner and clear omitted description",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"quantity": 2, "policy": "immediate"}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(2, nil)

				ownerships.EXPECT().
					Save(gomock.Any(), &domain.Ownership{
						Key:      key,
						Quantity: 2,
						Policy:   domain.Immediate,
					}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 2,
				"policy": "immediate",
				"description": ""
			}`,
		},
		{
			name: "success: update policy and description",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 3,
				"policy": "disable",
				"description": "倉庫"
			}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				requests.EXPECT().
					HasPending(gomock.Any(), key).
					Return(false, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(0, nil)

				ownerships.EXPECT().
					Save(gomock.Any(), &domain.Ownership{
						Key:      key,
						Quantity: 3,
						Policy:   domain.Disable,
						Memo:     "倉庫",
					}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 3,
				"policy": "disable",
				"description": "倉庫"
			}`,
		},
		{
			name: "failure: missing ownership",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"quantity": 2, "policy": "immediate"}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "failure: body owner cannot override query owner",
			path: "/items/7/ownerships?ownerKind=user&ownerId=bob",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 1,
				"policy": "immediate"
			}`,
			wantStatus: http.StatusForbidden,
			wantBody:   `{"message": "操作する権限がありません"}`,
		},
		{
			name: "failure: owner change",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 3,
				"policy": "disable",
				"description": "倉庫"
			}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "所有者は変更できません"}`,
		},
		{
			name: "failure: quantity below borrowed quantity",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"quantity": 2, "policy": "immediate"}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(3, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "貸出中の数量より少なく設定することはできません"}`,
		},
		{
			name: "failure: pending request blocks policy change",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{
				"ownerKind": "user",
				"ownerId": "alice",
				"quantity": 3,
				"policy": "disable",
				"description": "倉庫"
			}`,
			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				requests.EXPECT().
					HasPending(gomock.Any(), key).
					Return(true, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "貸出中または申請中のため、この操作はできません"}`,
		},
		{
			name: "failure: invalid JSON",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "リクエストボディが不正です"}`,
		},
		{
			name: "failure: missing quantity",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"policy": "disable"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "quantityは必須です"}`,
		},
		{
			name: "failure: missing policy",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"quantity": 1}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "policyは必須です"}`,
		},
		{
			name: "failure: invalid owner kind in query",
			path: "/items/7/ownerships?ownerKind=team&ownerId=alice",
			body: `{"quantity": 2, "policy": "immediate"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なownerKindです"}`,
		},
		{
			name: "failure: invalid owner kind in body",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{
				"ownerKind": "team",
				"ownerId": "alice",
				"quantity": 3,
				"policy": "disable",
				"description": "倉庫"
			}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なownerKindです"}`,
		},
		{
			name: "failure: invalid policy",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",
			body: `{"quantity": 2, "policy": "invalid"}`,

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なpolicyです"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
			requests := mock_domain.NewMockRequestRepository(ctrl)
			transactions := mock_domain.NewMockTransactionRepository(ctrl)
			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{
							Ownership:   ownerships,
							Request:     requests,
							Transaction: transactions,
						})

					})

				tc.setup(ownerships, requests, transactions)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			groups := mock_domain.NewMockGroupRepository(ctrl)
			authorizer := usecase.NewAuthorizer(groups)
			ownershipUC := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			h := NewHandler(nil, ownershipUC, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodPatch, tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-Forwarded-User", "alice")
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}

func TestDeleteOwnership(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	current := &domain.Ownership{
		Key:      key,
		Quantity: 3,
		Policy:   domain.Immediate,
		Memo:     "本棚",
	}

	tests := []struct {
		name string
		path string

		setup      func(*mock_domain.MockTxOwnershipRepository, *mock_domain.MockRequestRepository, *mock_domain.MockTransactionRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: delete unused ownership",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",

			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(0, nil)

				requests.EXPECT().
					HasPending(gomock.Any(), key).
					Return(false, nil)

				ownerships.EXPECT().
					Delete(gomock.Any(), key).
					Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "failure: missing ownership",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",

			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "failure: another user",
			path: "/items/7/ownerships?ownerKind=user&ownerId=bob",

			wantStatus: http.StatusForbidden,
			wantBody:   `{"message": "操作する権限がありません"}`,
		},
		{
			name: "failure: active loan",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",

			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(1, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "貸出中または申請中のため、この操作はできません"}`,
		},
		{
			name: "failure: pending request",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",

			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(current, nil)

				transactions.EXPECT().
					SumBorrowedQuantity(gomock.Any(), key).
					Return(0, nil)

				requests.EXPECT().
					HasPending(gomock.Any(), key).
					Return(true, nil)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "貸出中または申請中のため、この操作はできません"}`,
		},
		{
			name: "failure: repository error",
			path: "/items/7/ownerships?ownerKind=user&ownerId=alice",

			setup: func(
				ownerships *mock_domain.MockTxOwnershipRepository,
				requests *mock_domain.MockRequestRepository,
				transactions *mock_domain.MockTransactionRepository,
			) {
				ownerships.EXPECT().
					GetForUpdate(gomock.Any(), key).
					Return(nil, errors.New("get failed"))
			},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"message": "Internal Server Error"}`,
		},
		{
			name: "failure: invalid owner kind",
			path: "/items/7/ownerships?ownerKind=team&ownerId=alice",

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なownerKindです"}`,
		},
		{
			name: "failure: missing owner ID",
			path: "/items/7/ownerships?ownerKind=user",

			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: missing owner kind",
			path: "/items/7/ownerships?ownerId=alice",

			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: invalid item ID",
			path: "/items/0/ownerships?ownerKind=user&ownerId=alice",

			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なitemIDです"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
			requests := mock_domain.NewMockRequestRepository(ctrl)
			transactions := mock_domain.NewMockTransactionRepository(ctrl)
			manager := mock_domain.NewMockTxManager[usecase.OwnershipRepositories](ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(usecase.OwnershipRepositories) error) error {
						return fn(usecase.OwnershipRepositories{
							Ownership:   ownerships,
							Request:     requests,
							Transaction: transactions,
						})

					})

				tc.setup(ownerships, requests, transactions)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			groups := mock_domain.NewMockGroupRepository(ctrl)
			authorizer := usecase.NewAuthorizer(groups)
			ownershipUC := usecase.NewOwnershipUseCase(nil, manager, authorizer)
			h := NewHandler(nil, ownershipUC, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			req.Header.Set("X-Forwarded-User", "alice")

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			} else if tc.wantStatus == http.StatusOK {
				assert.Empty(t, rec.Body.String())
			}
		})
	}
}
