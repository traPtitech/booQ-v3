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

func TestPostComment(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := domain.Comment{
		ItemID: 7,
		UserID: "kavos",
		Text:   "面白い本でした！",
	}
	created := domain.Comment{
		ID:        1,
		ItemID:    7,
		UserID:    "kavos",
		Text:      "面白い本でした！",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name        string
		path        string
		userHeader  string
		body        string
		setup       func(*mock_domain.MockCommentRepository)
		wantStatus  int
		wantBody    string
		hideMessage string
	}{
		{
			name:       "success: content only",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			setup: func(repo *mock_domain.MockCommentRepository) {
				repo.EXPECT().
					Create(gomock.Any(), input).
					Return(&created, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 1,
				"itemId": 7,
				"userId": "kavos",
				"content": "面白い本でした！",
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name:       "success: matching itemId and userId in body",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"itemId": 7, "userId": "kavos", "content": "面白い本でした！"}`,
			setup: func(repo *mock_domain.MockCommentRepository) {
				repo.EXPECT().
					Create(gomock.Any(), input).
					Return(&created, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 1,
				"itemId": 7,
				"userId": "kavos",
				"content": "面白い本でした！",
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name:       "success: empty content",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"content": ""}`,
			setup: func(repo *mock_domain.MockCommentRepository) {
				emptyInput := domain.Comment{
					ItemID: 7,
					UserID: "kavos",
					Text:   "",
				}
				emptyCreated := domain.Comment{
					ID:        2,
					ItemID:    7,
					UserID:    "kavos",
					Text:      "",
					CreatedAt: now,
					UpdatedAt: now,
				}
				repo.EXPECT().
					Create(gomock.Any(), emptyInput).
					Return(&emptyCreated, nil)
			},
			wantStatus: http.StatusOK,
			wantBody: `{
				"id": 2,
				"itemId": 7,
				"userId": "kavos",
				"content": "",
				"createdAt": "2026-01-01T00:00:00Z",
				"updatedAt": "2026-01-01T00:00:00Z",
				"deletedAt": null
			}`,
		},
		{
			name:       "failure: missing auth header",
			path:       "/items/7/comments",
			body:       `{"content": "面白い本でした！"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "failure: invalid JSON body",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"content": 123}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "リクエストボディが不正です"}`,
		},
		{
			name:       "failure: non-numeric itemId in path",
			path:       "/items/bad/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "failure: zero itemId in path",
			path:       "/items/0/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なitemIDです"}`,
		},
		{
			name:       "failure: negative itemId in path",
			path:       "/items/-1/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "不正なitemIDです"}`,
		},
		{
			name:       "failure: mismatched itemId in body",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"itemId": 8, "content": "面白い本でした！"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "itemIdが違います"}`,
		},
		{
			name:       "failure: mismatched userId in body",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"userId": "other", "content": "面白い本でした！"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "userIdがログインユーザーと一致しません"}`,
		},
		{
			name:       "failure: missing content",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"message": "contentは必須です"}`,
		},
		{
			name:       "failure: item not found",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			setup: func(repo *mock_domain.MockCommentRepository) {
				repo.EXPECT().
					Create(gomock.Any(), input).
					Return(nil, domain.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "failure: unexpected repository error",
			path:       "/items/7/comments",
			userHeader: "kavos",
			body:       `{"content": "面白い本でした！"}`,
			setup: func(repo *mock_domain.MockCommentRepository) {
				repo.EXPECT().
					Create(gomock.Any(), input).
					Return(nil, errors.New("secret db error"))
			},
			wantStatus:  http.StatusInternalServerError,
			hideMessage: "secret db error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.CommentRepository](ctrl)
			repo := mock_domain.NewMockCommentRepository(ctrl)
			if tc.setup != nil {
				manager.EXPECT().
					WithinTx(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(domain.CommentRepository) error) error {
						return fn(repo)
					})
				tc.setup(repo)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)

			uc := usecase.NewCommentUseCase(manager)
			h := handler.NewHandler(nil, nil, nil, nil, uc)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			if tc.userHeader != "" {
				req.Header.Set("X-Forwarded-User", tc.userHeader)
			}
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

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
