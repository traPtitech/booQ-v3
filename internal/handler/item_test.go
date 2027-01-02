package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func TestPostItem(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := domain.Item{
		Name: "本",
		ISBN: new("9784041026403"),
		Tags: []string{"小説"},
	}

	created := input
	created.ID = 7
	created.CreatedAt = now
	created.UpdatedAt = now

	tests := []struct {
		name       string
		body       string
		setup      func(*mock_domain.MockItemRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: create with duplicate tags",
			body: `{
				"name": "本",
				"description": "",
				"imgUrl": "",
				"isbn": "9784041026403",
				"tags": ["小説", "小説"]
			}`,
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					Create(gomock.Any(), input).
					Return(&created, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 7,
				"name": "本",
				"description": "",
				"imgUrl": "",
				"isbn": "9784041026403",
				"tags": ["小説"],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name: "success: omitted strings default to empty",
			body: `{}`,
			setup: func(repo *mock_domain.MockItemRepository) {
				saved := domain.Item{
					ID:        7,
					CreatedAt: now,
					UpdatedAt: now,
				}

				repo.EXPECT().
					Create(gomock.Any(), domain.Item{}).
					Return(&saved, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 7,
				"name": "",
				"description": "",
				"imgUrl": "",
				"tags": [],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name:       "failure: invalid tags type",
			body:       `{"name": "本", "description": "", "imgUrl": "", "tags": 42}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "リクエストボディが不正です"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.ItemRepository](ctrl)
			repo := mock_domain.NewMockItemRepository(ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(domain.ItemRepository) error) error {
						return fn(repo)
					})

				tc.setup(repo)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			items := usecase.NewItemUseCase(manager)
			h := handler.NewHandler(items, nil, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(tc.body))
			req.Header.Set("X-Forwarded-User", "test")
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

func TestGetItemDetail(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	book := &domain.ItemDetail{
		Item: &domain.Item{
			ID:        7,
			Name:      "本",
			ISBN:      new("9784041026403"),
			Tags:      []string{"小説"},
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	owner := &domain.Ownership{
		Key: domain.OwnershipKey{
			ItemID:    1,
			OwnerKind: domain.OwnerGroup,
			OwnerID:   "traP",
		},
		Quantity: 2,
		Policy:   domain.ApprovalRequired,
		Memo:     "部室",
	}

	detail := &domain.ItemDetail{
		Item: &domain.Item{
			ID:        1,
			Name:      "備品",
			CreatedAt: now,
			UpdatedAt: now,
		},
		Comments: []*domain.Comment{
			{
				ID:        5,
				ItemID:    1,
				UserID:    "alice",
				Text:      "便利",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		Likes: []*domain.Like{
			{
				ItemID: 1,
				UserID: "bob",
			},
		},
		Ownerships: []*domain.OwnershipDetail{
			{
				Ownership: owner,
			},
		},
	}

	tests := []struct {
		name        string
		path        string
		anonymous   bool
		setup       func(*mock_domain.MockItemRepository)
		wantStatus  int
		wantBody    string
		hideMessage string
	}{
		{
			name: "success: without related records",
			path: "/items/7",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					GetDetailByID(gomock.Any(), 7).
					Return(book, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 7,
				"name": "本",
				"description": "",
				"imgUrl": "",
				"isbn": "9784041026403",
				"tags": ["小説"],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null,
				"comments": [],
				"likes": [],
				"ownerships": []
			}`,
		},
		{
			name: "success: with comments, likes and ownerships",
			path: "/items/1",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					GetDetailByID(gomock.Any(), 1).
					Return(detail, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 1,
				"name": "備品",
				"description": "",
				"imgUrl": "",
				"tags": [],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null,
				"comments": [
					{
						"id": 5,
						"itemId": 1,
						"userId": "alice",
						"content": "便利",
						"createdAt": "2026-01-01T00:00:00Z",
						"updatedAt": "2026-01-01T00:00:00Z",
						"deletedAt": null
					}
				],
				"likes": [
					{
						"itemId": 1,
						"userId": "bob"
					}
				],
				"ownerships": [
					{
						"itemId": 1,
						"ownerKind": "group",
						"ownerId": "traP",
						"quantity": 2,
						"policy": "approval_required",
						"description": "部室"
					}
				]
			}`,
		},
		{
			name:       "failure: missing user header",
			path:       "/items/1",
			anonymous:  true,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "failure: unexpected API prefix",
			path:       "/api/items/1",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "failure: non-numeric ID",
			path:       "/items/bad",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: zero ID",
			path:       "/items/0",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なitemIDです"}`,
		},
		{
			name: "failure: deleted item",
			path: "/items/7",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					GetDetailByID(gomock.Any(), 7).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "failure: hide internal error details",
			path: "/items/3",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					GetDetailByID(gomock.Any(), 3).
					Return(nil, errors.New("private DB details"))
			},
			wantStatus:  http.StatusInternalServerError,
			hideMessage: "private DB details",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.ItemRepository](ctrl)
			repo := mock_domain.NewMockItemRepository(ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinReadOnlyTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(domain.ItemRepository) error) error {
						return fn(repo)
					})

				tc.setup(repo)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			items := usecase.NewItemUseCase(manager)
			h := handler.NewHandler(items, nil, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if !tc.anonymous {
				req.Header.Set("X-Forwarded-User", "test")
			}

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantBody != "" {
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
			if tc.hideMessage != "" {
				assert.NotContains(t, rec.Body.String(), tc.hideMessage)
			}
		})
	}
}

func TestPatchItem(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := domain.Item{
		ID:        7,
		Name:      "新しい本",
		CreatedAt: now,
		UpdatedAt: now.Add(time.Hour),
	}

	tests := []struct {
		name       string
		path       string
		body       string
		setup      func(*mock_domain.MockItemRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: preserve omitted ISBN and tags",
			path: "/items/7",
			body: `{"name": "新しい本"}`,
			setup: func(repo *mock_domain.MockItemRepository) {
				input := domain.Item{
					ID:   7,
					Name: updated.Name,
				}

				saved := updated
				saved.ISBN = new("9784041026403")
				saved.Tags = []string{"小説"}

				repo.EXPECT().
					Update(gomock.Any(), input).
					Return(&saved, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 7,
				"name": "新しい本",
				"description": "",
				"imgUrl": "",
				"isbn": "9784041026403",
				"tags": ["小説"],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T01:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name: "success: clear ISBN and tags",
			path: "/items/7",
			body: `{
				"name": "新しい本",
				"description": "",
				"imgUrl": "",
				"isbn": "",
				"tags": []
			}`,
			setup: func(repo *mock_domain.MockItemRepository) {
				input := domain.Item{
					ID:   7,
					Name: updated.Name,
					ISBN: new(""),
					Tags: []string{},
				}

				repo.EXPECT().
					Update(gomock.Any(), input).
					Return(&updated, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 7,
				"name": "新しい本",
				"description": "",
				"imgUrl": "",
				"tags": [],
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T01:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name:       "failure: invalid JSON",
			path:       "/items/1",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "リクエストボディが不正です"}`,
		},
		{
			name: "failure: item not found",
			path: "/items/2",
			body: `{"name": "本", "description": "", "imgUrl": ""}`,
			setup: func(repo *mock_domain.MockItemRepository) {
				input := domain.Item{
					ID:   2,
					Name: "本",
				}

				repo.EXPECT().
					Update(gomock.Any(), input).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.ItemRepository](ctrl)
			repo := mock_domain.NewMockItemRepository(ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(domain.ItemRepository) error) error {
						return fn(repo)
					})

				tc.setup(repo)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			items := usecase.NewItemUseCase(manager)
			h := handler.NewHandler(items, nil, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodPatch, tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-Forwarded-User", "test")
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

func TestDeleteItem(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		setup      func(*mock_domain.MockItemRepository)
		wantStatus int
		wantBody   string
	}{
		{
			name: "success: delete unused item",
			path: "/items/7",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					Delete(gomock.Any(), 7).
					Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "failure: active loan or pending request",
			path: "/items/1",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					Delete(gomock.Any(), 1).
					Return(domain.ErrOwnershipInUse)
			},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "貸出中または申請中の物品は削除できません"}`,
		},
		{
			name: "failure: item not found",
			path: "/items/2",
			setup: func(repo *mock_domain.MockItemRepository) {
				repo.EXPECT().
					Delete(gomock.Any(), 2).
					Return(domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.ItemRepository](ctrl)
			repo := mock_domain.NewMockItemRepository(ctrl)
			manager.EXPECT().
				WithinTx(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, fn func(domain.ItemRepository) error) error {
					return fn(repo)
				})

			tc.setup(repo)

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			items := usecase.NewItemUseCase(manager)
			h := handler.NewHandler(items, nil, nil, nil, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			req.Header.Set("X-Forwarded-User", "test")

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
