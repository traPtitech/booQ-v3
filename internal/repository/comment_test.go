package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

func newCommentForTest(tx *sql.Tx) domain.CommentRepository {
	return NewCommentRepository(tx)
}

func TestCommentRepositoryCreate(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, jst)

	tests := []struct {
		name        string
		seedItem    bool
		itemDeleted bool
		input       domain.Comment
		wantErr     error
	}{
		{
			name:     "success: create comment for existing item",
			seedItem: true,
			input: domain.Comment{
				ItemID: 1,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
		},
		{
			name: "failure: item does not exist",
			input: domain.Comment{
				ItemID: 99999,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name:        "failure: item is soft deleted",
			seedItem:    true,
			itemDeleted: true,
			input: domain.Comment{
				ItemID: 1,
				UserID: "kavos",
				Text:   "面白い本でした！",
			},
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			if tc.seedItem {
				var deletedAt any
				if tc.itemDeleted {
					deletedAt = now
				}
				_, err := db.ExecContext(t.Context(),
					"INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
					tc.input.ItemID, "小説 天気の子", "説明", "https://example.com/image.jpg", now, now, deletedAt,
				)
				require.NoError(t, err)
			}

			manager := NewTxManager(db, newCommentForTest)

			var created *domain.Comment
			err := manager.WithinTx(t.Context(), func(repo domain.CommentRepository) error {
				var err error
				created, err = repo.Create(t.Context(), tc.input)
				return err
			})
			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.Nil(t, created)
				return
			}

			require.NotNil(t, created)
			assert.Positive(t, created.ID)
			assert.Equal(t, tc.input.ItemID, created.ItemID)
			assert.Equal(t, tc.input.UserID, created.UserID)
			assert.Equal(t, tc.input.Text, created.Text)
			assert.False(t, created.CreatedAt.IsZero())
			assert.False(t, created.UpdatedAt.IsZero())
			assert.Nil(t, created.DeletedAt)

			saved, err := sqlc.New(db).GetCommentByID(t.Context(), int64(created.ID))
			require.NoError(t, err)
			assert.Equal(t, int64(created.ID), saved.ID)
			assert.Equal(t, int64(created.ItemID), saved.ItemID)
			assert.Equal(t, created.UserID, saved.UserID)
			assert.Equal(t, created.Text, saved.Text)
			assert.True(t, created.CreatedAt.Equal(saved.CreatedAt))
			assert.True(t, created.UpdatedAt.Equal(saved.UpdatedAt))
		})
	}
}
