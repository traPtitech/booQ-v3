package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/handler"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/middleware"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestGetTransactions(t *testing.T) {
	record := &domain.Transaction{
		ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		OwnershipKey: domain.OwnershipKey{
			ItemID:    7,
			OwnerKind: domain.OwnerGroup,
			OwnerID:   "traP",
		},
		BorrowerID:       "bob",
		Quantity:         1,
		Purpose:          "読書",
		DueAt:            time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		BorrowInClubRoom: true,
		Status:           domain.Returned,
		CheckedOutAt:     time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC),
		ReturnedAt:       new(time.Date(2029, 1, 2, 0, 0, 0, 0, time.UTC)),
		ReturnMessage:    "返却しました",
	}

	tests := []struct {
		name       string
		path       string
		setup      func(*mock_domain.MockTransactionRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: filter by item ID",
			path: "/transactions?itemId=7",
			setup: func(repo *mock_domain.MockTransactionRepository) {

				repo.EXPECT().
					List(gomock.Any(), new(7)).
					Return([]*domain.Transaction{record}, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `[{
				"id": "123e4567-e89b-12d3-a456-426614174000",
				"itemId": 7,
				"ownerKind": "group",
				"ownerId": "traP",
				"borrowerId": "bob",
				"quantity": 1,
				"purpose": "読書",
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowInClubRoom": true,
				"status": "returned",
				"checkedOutAt": "2029-01-01T00:00:00Z",
				"returnedAt": "2029-01-02T00:00:00Z",
				"returnMessage": "返却しました"
			}]`,
		},
		{
			name: "success: no filters or results",
			path: "/transactions",
			setup: func(repo *mock_domain.MockTransactionRepository) {
				repo.EXPECT().
					List(gomock.Any(), nil).
					Return(nil, nil)
			},
			wantStatus: http.StatusOK,
			wantBody:   "[]",
		},
		{
			name: "failure: repository error",
			path: "/transactions",
			setup: func(repo *mock_domain.MockTransactionRepository) {
				repo.EXPECT().
					List(gomock.Any(), nil).
					Return(nil, errors.New("list failed"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "failure: nonnumeric item ID",
			path:       "/transactions?itemId=x",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: zero item ID",
			path:       "/transactions?itemId=0",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			transactions := mock_domain.NewMockTransactionRepository(ctrl)

			if tc.setup != nil {
				tc.setup(transactions)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			uc := usecase.NewTransactionUseCase(nil, nil, transactions, nil)
			h := handler.NewHandler(nil, nil, uc, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("X-Forwarded-User", "alice")

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}

func TestGetBorrowRequests(t *testing.T) {
	record := &domain.TransactionRequest{
		ID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		OwnershipKey: domain.OwnershipKey{
			ItemID:    7,
			OwnerKind: domain.OwnerGroup,
			OwnerID:   "traP",
		},
		BorrowerID:       "bob",
		Quantity:         1,
		Purpose:          "読書",
		DueAt:            time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		BorrowInClubRoom: true,
		Status:           domain.Cancelled,
	}

	tests := []struct {
		name       string
		path       string
		setup      func(*mock_domain.MockRequestRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: combined filters including cancelled",
			path: "/transaction-requests?itemId=7&ownerKind=group&ownerId=traP&borrowerId=bob&status=cancelled",
			setup: func(repo *mock_domain.MockRequestRepository) {
				query := domain.TransactionRequestQuery{
					ItemID:     new(7),
					OwnerKind:  new(domain.OwnerGroup),
					OwnerID:    new("traP"),
					BorrowerID: new("bob"),
					Status:     new(domain.Cancelled),
				}

				repo.EXPECT().
					List(gomock.Any(), query).
					Return([]*domain.TransactionRequest{record}, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `[{
				"id": "123e4567-e89b-12d3-a456-426614174000",
				"itemId": 7,
				"ownerKind": "group",
				"ownerId": "traP",
				"borrowerId": "bob",
				"quantity": 1,
				"purpose": "読書",
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowInClubRoom": true,
				"status": "cancelled",
				"replyMessage": ""
			}]`,
		},
		{
			name: "success: no filters or results",
			path: "/transaction-requests",
			setup: func(repo *mock_domain.MockRequestRepository) {
				repo.EXPECT().
					List(gomock.Any(), domain.TransactionRequestQuery{}).
					Return(nil, nil)
			},
			wantStatus: http.StatusOK,
			wantBody:   "[]",
		},
		{
			name: "failure: repository error",
			path: "/transaction-requests",
			setup: func(repo *mock_domain.MockRequestRepository) {
				repo.EXPECT().
					List(gomock.Any(), domain.TransactionRequestQuery{}).
					Return(nil, errors.New("list failed"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "failure: nonnumeric item ID",
			path:       "/transaction-requests?itemId=x",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: zero item ID",
			path:       "/transaction-requests?itemId=0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: invalid owner kind",
			path:       "/transaction-requests?ownerKind=team",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: invalid status",
			path:       "/transaction-requests?status=unknown",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			requests := mock_domain.NewMockRequestRepository(ctrl)

			if tc.setup != nil {
				tc.setup(requests)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			uc := usecase.NewTransactionUseCase(nil, requests, nil, nil)
			h := handler.NewHandler(nil, nil, uc, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("X-Forwarded-User", "alice")

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}

func TestPostBorrow(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	const minimal = `{
		"itemId": 7,
		"ownerKind": "user",
		"ownerId": "bob",
		"quantity": 1,
		"dueAt": "2030-01-01T00:00:00Z"
	}`

	tests := []struct {
		name         string
		body         string
		policy       domain.LendingPolicy
		wantPurpose  string
		wantClubRoom bool
		wantStatus   int
		wantBody     string
	}{
		{
			name:       "success: authenticated borrower and defaults",
			body:       minimal,
			policy:     domain.Immediate,
			wantStatus: http.StatusOK,
		},
		{
			name: "success: explicit borrower and club room",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowerId": "alice",
				"purpose": "読書",
				"borrowInClubRoom": true
			}`,
			policy:       domain.Immediate,
			wantPurpose:  "読書",
			wantClubRoom: true,
			wantStatus:   http.StatusOK,
		},
		{
			name:       "failure: policy mismatch",
			body:       minimal,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusConflict,
			wantBody:   `{"message":"この物品は貸出申請が必要です"}`,
		},
		{
			name:       "failure: lending disabled",
			body:       minimal,
			policy:     domain.Disable,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: different borrower",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowerId": "eve"
			}`,
			wantBody:   `{"message": "borrowerIdがログインユーザーと一致しません"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: invalid body",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: invalid quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 0,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			policy:     domain.Immediate,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: insufficient quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 3,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			policy:     domain.Immediate,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: past due date",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "1999-01-01T00:00:00Z"
			}`,
			policy:     domain.Immediate,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: missing itemId",
			body: `{
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"itemIdが必要です"}`,
		},
		{
			name: "failure: missing ownerKind",
			body: `{
				"itemId": 7,
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"ownerKindが必要です"}`,
		},
		{
			name: "failure: missing ownerId",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"ownerIdが必要です"}`,
		},
		{
			name: "failure: missing quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"quantityが必要です"}`,
		},
		{
			name: "failure: missing dueAt",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"dueAtが必要です"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)

				transactions := mock_domain.NewMockTransactionRepository(ctrl)

				if tc.policy != "" {
					manager.EXPECT().
						WithinTx(gomock.Any(), gomock.Any()).
						DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
							return fn(usecase.LendingRepositories{
								Ownership:   ownerships,
								Transaction: transactions,
							})
						})

					ownerships.EXPECT().
						GetForUpdate(gomock.Any(), key).
						Return(&domain.Ownership{
							Key:      key,
							Quantity: 2,
							Policy:   tc.policy,
						}, nil)
				}

				if tc.policy == domain.Immediate {
					transactions.EXPECT().
						SumBorrowedQuantity(gomock.Any(), key).
						Return(0, nil)
				}

				var id uuid.UUID
				if tc.wantStatus == http.StatusOK {
					transactions.EXPECT().
						Create(gomock.Any(), gomock.Any()).
						DoAndReturn(func(_ context.Context, saved *domain.Transaction) (*domain.Transaction, error) {
							assert.NotEqual(t, uuid.Nil, saved.ID)
							id = saved.ID
							assert.Equal(t, key, saved.OwnershipKey)
							assert.Equal(t, "alice", saved.BorrowerID)
							assert.Equal(t, 1, saved.Quantity)
							assert.Equal(t, tc.wantPurpose, saved.Purpose)
							assert.Equal(t, tc.wantClubRoom, saved.BorrowInClubRoom)
							assert.Equal(t, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), saved.DueAt)
							return saved, nil
						})
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(manager, nil, transactions, nil)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(tc.body))
				req.Header.Set("X-Forwarded-User", "alice")
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantBody != "" {
					assert.JSONEq(t, tc.wantBody, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					var got openapi.Transaction
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
					assert.Equal(t, &id, got.Id)
					assert.Equal(t, new("alice"), got.BorrowerId)
					assert.Equal(t, &tc.wantClubRoom, got.BorrowInClubRoom)
					assert.Equal(t, &tc.wantPurpose, got.Purpose)
					assert.Equal(t, new(openapi.Borrowed), got.Status)
					assert.Nil(t, got.ReturnedAt)
				}
			})
		})
	}
}

func TestPostBorrowRequest(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	const minimal = `{
		"itemId": 7,
		"ownerKind": "user",
		"ownerId": "bob",
		"quantity": 1,
		"dueAt": "2030-01-01T00:00:00Z"
	}`

	tests := []struct {
		name         string
		body         string
		policy       domain.LendingPolicy
		wantPurpose  string
		wantClubRoom bool
		wantStatus   int
		wantBody     string
	}{
		{
			name:       "success: authenticated borrower and defaults",
			body:       minimal,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusOK,
		},
		{
			name: "success: explicit borrower and club room",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowerId": "alice",
				"purpose": "読書",
				"borrowInClubRoom": true
			}`,
			policy:       domain.ApprovalRequired,
			wantPurpose:  "読書",
			wantClubRoom: true,
			wantStatus:   http.StatusOK,
		},
		{
			name:       "failure: policy mismatch",
			body:       minimal,
			policy:     domain.Immediate,
			wantStatus: http.StatusConflict,
			wantBody:   `{"message":"この物品は貸出申請が不要です"}`,
		},
		{
			name:       "failure: lending disabled",
			body:       minimal,
			policy:     domain.Disable,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: different borrower",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z",
				"borrowerId": "eve"
			}`,
			wantBody:   `{"message": "borrowerIdがログインユーザーと一致しません"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: invalid body",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: invalid quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 0,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: insufficient quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 3,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: past due date",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "1999-01-01T00:00:00Z"
			}`,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "failure: missing itemId",
			body: `{
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"itemIdが必要です"}`,
		},
		{
			name: "failure: missing ownerKind",
			body: `{
				"itemId": 7,
				"ownerId": "bob",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"ownerKindが必要です"}`,
		},
		{
			name: "failure: missing ownerId",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"quantity": 1,
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"ownerIdが必要です"}`,
		},
		{
			name: "failure: missing quantity",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"dueAt": "2030-01-01T00:00:00Z"
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"quantityが必要です"}`,
		},
		{
			name: "failure: missing dueAt",
			body: `{
				"itemId": 7,
				"ownerKind": "user",
				"ownerId": "bob",
				"quantity": 1
			}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message":"dueAtが必要です"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
				requests := mock_domain.NewMockRequestRepository(ctrl)

				if tc.policy != "" {
					manager.EXPECT().
						WithinTx(gomock.Any(), gomock.Any()).
						DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
							return fn(usecase.LendingRepositories{
								Ownership: ownerships,
								Request:   requests,
							})
						})

					ownerships.EXPECT().
						GetForUpdate(gomock.Any(), key).
						Return(&domain.Ownership{
							Key:      key,
							Quantity: 2,
							Policy:   tc.policy,
						}, nil)
				}

				var id uuid.UUID
				if tc.wantStatus == http.StatusOK {
					requests.EXPECT().
						Create(gomock.Any(), gomock.Any()).
						DoAndReturn(func(_ context.Context, saved *domain.TransactionRequest) (*domain.TransactionRequest, error) {
							assert.NotEqual(t, uuid.Nil, saved.ID)
							id = saved.ID
							assert.Equal(t, key, saved.OwnershipKey)
							assert.Equal(t, "alice", saved.BorrowerID)
							assert.Equal(t, 1, saved.Quantity)
							assert.Equal(t, tc.wantPurpose, saved.Purpose)
							assert.Equal(t, tc.wantClubRoom, saved.BorrowInClubRoom)
							assert.Equal(t, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), saved.DueAt)
							return saved, nil
						})
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(manager, requests, nil, nil)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, "/transaction-requests", strings.NewReader(tc.body))
				req.Header.Set("X-Forwarded-User", "alice")
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantBody != "" {
					assert.JSONEq(t, tc.wantBody, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					var got openapi.TransactionRequest
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
					assert.Equal(t, &id, got.Id)
					assert.Equal(t, new("alice"), got.BorrowerId)
					assert.Equal(t, &tc.wantClubRoom, got.BorrowInClubRoom)
					assert.Equal(t, &tc.wantPurpose, got.Purpose)
					assert.Equal(t, new(openapi.Pending), got.Status)
				}
			})
		})
	}
}

func TestPostBorrowRequestApprove(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	path := fmt.Sprintf("/transaction-requests/%s/approve", id)
	userKey := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	tests := []struct {
		name string

		invalidInput bool
		actor        string
		group        *domain.Group
		groupErr     error

		path       string
		body       string
		message    string
		getErr     error
		saveErr    error
		policy     domain.LendingPolicy
		wantStatus int
	}{
		{
			name:       "failure: unrelated user",
			actor:      "eve",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "success: group admin deciding own request",
			actor:      "carol",
			group:      &domain.Group{ID: "traP", AdminIDs: []string{"carol"}},
			path:       path,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusOK,
		},
		{
			name:       "failure: borrower without owner permission",
			actor:      "carol",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: not a group admin",
			actor:      "alice",
			group:      &domain.Group{ID: "traP", AdminIDs: []string{"bob"}},
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: missing group",
			actor:      "alice",
			groupErr:   domain.ErrNotFound,
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: group lookup failed",
			actor:      "alice",
			groupErr:   errors.New("group lookup failed"),
			path:       path,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "success: approve with message",
			actor:      "bob",
			path:       path,
			body:       `{"replyMessage":"確認しました"}`,
			message:    "確認しました",
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusOK,
		},
		{
			name:       "success: omitted message",
			actor:      "bob",
			path:       path,
			policy:     domain.ApprovalRequired,
			wantStatus: http.StatusOK,
		},
		{
			name:         "failure: invalid body",
			invalidInput: true,
			actor:        "bob",
			path:         path,
			body:         `{`,
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:         "failure: invalid UUID",
			invalidInput: true,
			actor:        "bob",
			path:         "/transaction-requests/invalid/approve",
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:       "failure: not found",
			actor:      "bob",
			path:       path,
			getErr:     domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "failure: policy changed",
			actor:      "bob",
			path:       path,
			policy:     domain.Immediate,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: concurrent update",
			actor:      "bob",
			path:       path,
			policy:     domain.ApprovalRequired,
			saveErr:    domain.ErrInvalidState,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				groups := mock_domain.NewMockGroupRepository(ctrl)
				authorizer := usecase.NewAuthorizer(groups)
				key := userKey
				if tc.group != nil || tc.groupErr != nil {
					key.OwnerKind = domain.OwnerGroup
					key.OwnerID = "traP"
					groups.EXPECT().
						GetByID(gomock.Any(), key.OwnerID).
						Return(tc.group, tc.groupErr)
				}

				manager := mock_domain.NewMockTxManager[usecase.LendingRepositories](ctrl)
				ownerships := mock_domain.NewMockTxOwnershipRepository(ctrl)
				requests := mock_domain.NewMockRequestRepository(ctrl)
				transactions := mock_domain.NewMockTransactionRepository(ctrl)

				if !tc.invalidInput {
					current := &domain.TransactionRequest{
						ID:           id,
						OwnershipKey: key,
						BorrowerID:   "carol",
						Quantity:     1,
						DueAt:        time.Now().Add(time.Hour),
						Status:       domain.Pending,
					}
					if tc.getErr != nil {
						current = nil
					}

					requests.EXPECT().
						GetByID(gomock.Any(), id).
						Return(current, tc.getErr)

					if tc.policy != "" {
						manager.EXPECT().
							WithinTx(gomock.Any(), gomock.Any()).
							DoAndReturn(func(_ context.Context, fn func(usecase.LendingRepositories) error) error {
								return fn(usecase.LendingRepositories{
									Ownership:   ownerships,
									Transaction: transactions,
									Request:     requests,
								})
							})

						ownerships.EXPECT().
							GetForUpdate(gomock.Any(), key).
							Return(&domain.Ownership{
								Key:      key,
								Quantity: 2,
								Policy:   tc.policy,
							}, nil)
					}

					if tc.policy == domain.ApprovalRequired {
						transactions.EXPECT().
							SumBorrowedQuantity(gomock.Any(), key).
							Return(0, nil)
					}

					if tc.wantStatus == http.StatusOK || tc.saveErr != nil {
						updated := *current
						updated.Status = domain.Approved
						updated.DecidedAt = new(time.Now())
						updated.DecidedBy = tc.actor
						updated.ReplyMessage = tc.message

						requests.EXPECT().
							Save(gomock.Any(), &updated).
							Return(tc.saveErr)
					}
					if tc.wantStatus == http.StatusOK {
						transactions.EXPECT().
							Create(gomock.Any(), gomock.Any()).
							DoAndReturn(func(_ context.Context, loan *domain.Transaction) (*domain.Transaction, error) {
								assert.Equal(t, &id, loan.RequestID)
								assert.Equal(t, "carol", loan.BorrowerID)
								return loan, nil
							})
					}
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(manager, requests, transactions, authorizer)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("X-Forwarded-User", tc.actor)
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantStatus == http.StatusForbidden {
					assert.JSONEq(t, `{"message":"操作する権限がありません"}`, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					var got openapi.Transaction
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
					assert.Equal(t, new(openapi.Borrowed), got.Status)
					assert.Equal(t, new("carol"), got.BorrowerId)
					require.NotNil(t, got.Id)
					assert.NotEqual(t, id, *got.Id)
				}
			})
		})
	}
}

func TestPostBorrowRequestReject(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	path := fmt.Sprintf("/transaction-requests/%s/reject", id)
	userKey := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	tests := []struct {
		name string

		invalidInput bool
		actor        string
		group        *domain.Group
		groupErr     error

		path    string
		body    string
		message string
		getErr  error
		saveErr error

		wantStatus int
	}{
		{
			name:       "failure: unrelated user",
			actor:      "eve",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "success: group admin deciding own request",
			actor:      "carol",
			group:      &domain.Group{ID: "traP", AdminIDs: []string{"carol"}},
			path:       path,
			wantStatus: http.StatusOK,
		},
		{
			name:       "failure: borrower without owner permission",
			actor:      "carol",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: not a group admin",
			actor:      "alice",
			group:      &domain.Group{ID: "traP", AdminIDs: []string{"bob"}},
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: missing group",
			actor:      "alice",
			groupErr:   domain.ErrNotFound,
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: group lookup failed",
			actor:      "alice",
			groupErr:   errors.New("group lookup failed"),
			path:       path,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "success: reject with message",
			actor:      "bob",
			path:       path,
			body:       `{"replyMessage":"確認しました"}`,
			message:    "確認しました",
			wantStatus: http.StatusOK,
		},
		{
			name:       "success: omitted message",
			actor:      "bob",
			path:       path,
			wantStatus: http.StatusOK,
		},
		{
			name:         "failure: invalid body",
			invalidInput: true,
			actor:        "bob",
			path:         path,
			body:         `{`,
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:         "failure: invalid UUID",
			invalidInput: true,
			actor:        "bob",
			path:         "/transaction-requests/invalid/reject",
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:       "failure: not found",
			actor:      "bob",
			path:       path,
			getErr:     domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},

		{
			name:  "failure: concurrent update",
			actor: "bob",
			path:  path,

			saveErr:    domain.ErrInvalidState,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				groups := mock_domain.NewMockGroupRepository(ctrl)
				authorizer := usecase.NewAuthorizer(groups)
				key := userKey
				if tc.group != nil || tc.groupErr != nil {
					key.OwnerKind = domain.OwnerGroup
					key.OwnerID = "traP"
					groups.EXPECT().
						GetByID(gomock.Any(), key.OwnerID).
						Return(tc.group, tc.groupErr)
				}

				requests := mock_domain.NewMockRequestRepository(ctrl)

				if !tc.invalidInput {
					current := &domain.TransactionRequest{
						ID:           id,
						OwnershipKey: key,
						BorrowerID:   "carol",
						Quantity:     1,
						DueAt:        time.Now().Add(time.Hour),
						Status:       domain.Pending,
					}
					if tc.getErr != nil {
						current = nil
					}

					requests.EXPECT().
						GetByID(gomock.Any(), id).
						Return(current, tc.getErr)

					if tc.wantStatus == http.StatusOK || tc.saveErr != nil {
						updated := *current
						updated.Status = domain.Rejected
						updated.DecidedAt = new(time.Now())
						updated.DecidedBy = tc.actor
						updated.ReplyMessage = tc.message

						requests.EXPECT().
							Save(gomock.Any(), &updated).
							Return(tc.saveErr)
					}
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(nil, requests, nil, authorizer)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("X-Forwarded-User", tc.actor)
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantStatus == http.StatusForbidden {
					assert.JSONEq(t, `{"message":"操作する権限がありません"}`, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					var got openapi.TransactionRequest
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
					assert.Equal(t, new(openapi.Rejected), got.Status)
					assert.Equal(t, new("carol"), got.BorrowerId)
					assert.Equal(t, &id, got.Id)
					assert.Equal(t, &tc.message, got.ReplyMessage)
				}
			})
		})
	}
}

func TestPostBorrowRequestCancel(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	path := fmt.Sprintf("/transaction-requests/%s/cancel", id)
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	tests := []struct {
		name string

		invalidInput bool
		actor        string

		path string

		getErr  error
		saveErr error

		wantStatus int
	}{
		{
			name:       "failure: unrelated user",
			actor:      "eve",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: owner is not the borrower",
			actor:      "bob",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "success: cancel",
			actor:      "carol",
			path:       path,
			wantStatus: http.StatusOK,
		},

		{
			name:         "failure: invalid UUID",
			invalidInput: true,
			actor:        "carol",
			path:         "/transaction-requests/invalid/cancel",
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:       "failure: not found",
			actor:      "carol",
			path:       path,
			getErr:     domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},

		{
			name:  "failure: concurrent update",
			actor: "carol",
			path:  path,

			saveErr:    domain.ErrInvalidState,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				requests := mock_domain.NewMockRequestRepository(ctrl)

				if !tc.invalidInput {
					current := &domain.TransactionRequest{
						ID:           id,
						OwnershipKey: key,
						BorrowerID:   "carol",
						Quantity:     1,
						DueAt:        time.Now().Add(time.Hour),
						Status:       domain.Pending,
					}
					if tc.getErr != nil {
						current = nil
					}

					requests.EXPECT().
						GetByID(gomock.Any(), id).
						Return(current, tc.getErr)

					if tc.wantStatus == http.StatusOK || tc.saveErr != nil {
						updated := *current
						updated.Status = domain.Cancelled
						updated.DecidedAt = new(time.Now())
						updated.DecidedBy = tc.actor

						requests.EXPECT().
							Save(gomock.Any(), &updated).
							Return(tc.saveErr)
					}
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(nil, requests, nil, nil)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, tc.path, nil)
				req.Header.Set("X-Forwarded-User", tc.actor)
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantStatus == http.StatusForbidden {
					assert.JSONEq(t, `{"message":"操作する権限がありません"}`, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					assert.Empty(t, rec.Body.String())
				}
			})
		})
	}
}

func TestPostReturn(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	path := fmt.Sprintf("/transactions/%s/return", id)
	key := domain.OwnershipKey{
		ItemID:    7,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "bob",
	}

	tests := []struct {
		name string

		invalidInput bool
		actor        string

		path    string
		body    string
		message string
		getErr  error
		saveErr error

		wantStatus int
	}{
		{
			name:       "failure: unrelated user",
			actor:      "eve",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "failure: owner is not the borrower",
			actor:      "bob",
			path:       path,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "success: return with message",
			actor:      "carol",
			path:       path,
			body:       `{"returnMessage":"確認しました"}`,
			message:    "確認しました",
			wantStatus: http.StatusOK,
		},
		{
			name:       "success: omitted message",
			actor:      "carol",
			path:       path,
			wantStatus: http.StatusOK,
		},
		{
			name:         "failure: invalid body",
			invalidInput: true,
			actor:        "carol",
			path:         path,
			body:         `{`,
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:         "failure: invalid UUID",
			invalidInput: true,
			actor:        "carol",
			path:         "/transactions/invalid/return",
			wantStatus:   http.StatusBadRequest,
		},
		{
			name:       "failure: not found",
			actor:      "carol",
			path:       path,
			getErr:     domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},

		{
			name:  "failure: concurrent update",
			actor: "carol",
			path:  path,

			saveErr:    domain.ErrInvalidState,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				transactions := mock_domain.NewMockTransactionRepository(ctrl)

				if !tc.invalidInput {
					current := &domain.Transaction{
						ID:           id,
						OwnershipKey: key,
						BorrowerID:   "carol",
						Quantity:     1,
						DueAt:        time.Now().Add(time.Hour),
						Status:       domain.Borrowed,
					}
					if tc.getErr != nil {
						current = nil
					}

					transactions.EXPECT().
						GetByID(gomock.Any(), id).
						Return(current, tc.getErr)

					if tc.wantStatus == http.StatusOK || tc.saveErr != nil {
						updated := *current
						updated.Status = domain.Returned
						updated.ReturnedAt = new(time.Now())
						updated.ReturnMessage = tc.message

						transactions.EXPECT().
							Save(gomock.Any(), &updated).
							Return(tc.saveErr)
					}
				}

				e := echo.New()
				e.Use(middleware.AuthMiddleware)

				uc := usecase.NewTransactionUseCase(nil, nil, transactions, nil)
				h := handler.NewHandler(nil, nil, uc, nil, nil)
				openapi.RegisterHandlers(e, h)

				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("X-Forwarded-User", tc.actor)
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				require.Equal(t, tc.wantStatus, rec.Code, rec.Body.String())
				if tc.wantStatus == http.StatusForbidden {
					assert.JSONEq(t, `{"message":"操作する権限がありません"}`, rec.Body.String())
				}
				if tc.wantStatus == http.StatusOK {
					var got openapi.Transaction
					require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
					assert.Equal(t, new(openapi.Returned), got.Status)
					assert.Equal(t, new("carol"), got.BorrowerId)
					assert.Equal(t, &id, got.Id)
					assert.Equal(t, &tc.message, got.ReturnMessage)
				}
			})
		})
	}
}
