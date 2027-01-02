package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestCreateComment(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	errCreate := errors.New("create failed")

	tests := []struct {
		name     string
		authUser *string
		input    domain.Comment
		wantSave domain.Comment
		skipRepo bool
		repoErr  error
		want     *domain.Comment
		wantErr  error
	}{
		{
			name:     "success: create comment",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			wantSave: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			want: &domain.Comment{
				ID:        1,
				ItemID:    7,
				UserID:    "kavos",
				Text:      "面白い本でした！",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name:     "success: fill empty UserID with authenticated user",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 7,
				Text:   "面白い本でした！",
			},
			wantSave: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			want: &domain.Comment{
				ID:        1,
				ItemID:    7,
				UserID:    "kavos",
				Text:      "面白い本でした！",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name:     "failure: mismatched UserID",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 7,
				UserID: "other",
				Text:   "面白い本でした！",
			},
			skipRepo: true,
			wantErr:  domain.ErrForbidden,
		},
		{
			name: "failure: missing authenticated user",
			input: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			skipRepo: true,
			wantErr:  domain.ErrForbidden,
		},
		{
			name:     "failure: empty authenticated user",
			authUser: new(""),
			input: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			skipRepo: true,
			wantErr:  domain.ErrForbidden,
		},
		{
			name:     "failure: zero item ID",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 0,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			skipRepo: true,
			wantErr:  domain.ErrInvalidItemID,
		},
		{
			name:     "failure: negative item ID",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: -1,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			skipRepo: true,
			wantErr:  domain.ErrInvalidItemID,
		},
		{
			name:     "failure: item not found",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			wantSave: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			repoErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:     "failure: repository error",
			authUser: new("kavos"),
			input: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			wantSave: domain.Comment{
				ItemID: 7,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			repoErr: errCreate,
			wantErr: errCreate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			if tc.authUser != nil {
				ctx = auth.WithUserID(ctx, *tc.authUser)
			}

			ctrl := gomock.NewController(t)
			manager := mock_domain.NewMockTxManager[domain.CommentRepository](ctrl)
			repo := mock_domain.NewMockCommentRepository(ctrl)
			if !tc.skipRepo {
				manager.EXPECT().
					WithinTx(ctx, gomock.Any()).
					DoAndReturn(func(_ context.Context, fn func(domain.CommentRepository) error) error {
						return fn(repo)
					})
				repo.EXPECT().
					Create(ctx, tc.wantSave).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewCommentUseCase(manager)
			got, err := u.CreateComment(ctx, tc.input)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
