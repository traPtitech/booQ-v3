package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func newItemForTest(tx *sql.Tx) domain.ItemRepository {
	return NewItemRepository(tx)
}

func TestItemRepositoryGetByID(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	now := time.Date(2020, 1, 1, 12, 0, 0, 123456000, jst)

	tests := []struct {
		name    string
		seed    *domain.Item
		id      int
		want    *domain.Item
		wantErr error
	}{
		{
			name: "success: item with ISBN and sorted tags",
			seed: &domain.Item{
				ID:          1,
				Name:        "本",
				Description: "説明",
				ImgUrl:      "https://example.com/book.jpg",
				ISBN:        new("9784041026403"),
				Tags:        []string{"入門", "Go"},
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			id: 1,
			want: &domain.Item{
				ID:          1,
				Name:        "本",
				Description: "説明",
				ImgUrl:      "https://example.com/book.jpg",
				ISBN:        new("9784041026403"),
				Tags:        []string{"Go", "入門"},
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
		{
			name: "success: item without ISBN or tags",
			seed: &domain.Item{
				ID:        2,
				Name:      "備品",
				CreatedAt: now,
				UpdatedAt: now,
			},
			id: 2,
			want: &domain.Item{
				ID:        2,
				Name:      "備品",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name:    "failure: missing item",
			id:      1,
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: deleted item",
			seed: &domain.Item{
				ID:        1,
				Name:      "本",
				CreatedAt: now,
				UpdatedAt: now,
				DeletedAt: &now,
			},
			id:      1,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewItemRepository(setupTestDB(t))

			if item := tc.seed; item != nil {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
					VALUES (?, ?, ?, ?, ?, ?, ?)`,
					item.ID, item.Name, item.Description, item.ImgUrl,
					item.CreatedAt, item.UpdatedAt, item.DeletedAt,
				)
				require.NoError(t, err)

				if item.ISBN != nil {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO item_isbns (item_id, isbn) VALUES (?, ?)`,
						item.ID, *item.ISBN,
					)
					require.NoError(t, err)
				}

				for _, tag := range item.Tags {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO tags (item_id, name) VALUES (?, ?)`,
						item.ID, tag,
					)
					require.NoError(t, err)
				}
			}

			got, err := repo.GetByID(t.Context(), tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestItemRepositoryCreate(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.Item
		wantTags []string
		wantErr  error
	}{
		{
			name: "success: item without metadata",
			input: domain.Item{
				Name: "備品",
			},
		},
		{
			name: "success: save ISBN and tags",
			input: domain.Item{
				Name:        "本",
				Description: "説明",
				ImgUrl:      "https://example.com/book.jpg",
				ISBN:        new("9784041026403"),
				Tags:        []string{"入門", "Go"},
			},
			wantTags: []string{"Go", "入門"},
		},
		{
			name: "failure: duplicate tag rolls back item and ISBN",
			input: domain.Item{
				Name: "本",
				ISBN: new("9784041026403"),
				Tags: []string{"Go", "Go"},
			},
			wantErr: errDuplicateEntry,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewItemRepository(setupTestDB(t))

			var got *domain.Item
			err := NewTxManager(db, newItemForTest).WithinTx(t.Context(), func(items domain.ItemRepository) error {
				var err error
				got, err = items.Create(t.Context(), tc.input)
				return err
			})

			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.Nil(t, got)

				for _, table := range []string{"items", "item_isbns", "tags"} {
					var count int
					err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+table).Scan(&count)
					require.NoError(t, err)
					assert.Zero(t, count, table)
				}
				return
			}

			require.NotNil(t, got)
			assert.Positive(t, got.ID)
			assert.False(t, got.CreatedAt.IsZero())

			want := tc.input
			want.ID = got.ID
			want.Tags = tc.wantTags
			want.CreatedAt = got.CreatedAt
			want.UpdatedAt = got.CreatedAt
			assert.Equal(t, &want, got)

			saved, err := repo.GetByID(t.Context(), got.ID)
			require.NoError(t, err)
			assert.Equal(t, &want, saved)
		})
	}
}

func TestItemRepositoryUpdate(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	now := time.Date(2020, 1, 1, 12, 0, 0, 123456000, jst)
	book := domain.Item{
		ID:          1,
		Name:        "本",
		Description: "説明",
		ImgUrl:      "https://example.com/book.jpg",
		ISBN:        new("9784041026403"),
		Tags:        []string{"Go", "入門"},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	deletedBook := book
	deletedBook.DeletedAt = &now

	tests := []struct {
		name     string
		seed     *domain.Item
		id       int
		isbn     *string
		tags     []string
		wantISBN *string
		wantTags []string
		wantErr  error
	}{
		{
			name:     "success: preserve omitted ISBN and tags",
			seed:     &book,
			id:       1,
			wantISBN: new("9784041026403"),
			wantTags: []string{"Go", "入門"},
		},
		{
			name:     "success: replace ISBN and tags",
			seed:     &book,
			id:       1,
			isbn:     new("9780134190440"),
			tags:     []string{"新刊"},
			wantISBN: new("9780134190440"),
			wantTags: []string{"新刊"},
		},
		{
			name: "success: clear ISBN and tags",
			seed: &book,
			id:   1,
			isbn: new(""),
			tags: []string{},
		},
		{
			name:    "failure: missing item",
			id:      2,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: deleted item",
			seed:    &deletedBook,
			id:      1,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: duplicate tag rolls back all changes",
			seed:    &book,
			id:      1,
			isbn:    new("9780134190440"),
			tags:    []string{"新刊", "新刊"},
			wantErr: errDuplicateEntry,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewItemRepository(setupTestDB(t))

			if item := tc.seed; item != nil {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
					VALUES (?, ?, ?, ?, ?, ?, ?)`,
					item.ID, item.Name, item.Description, item.ImgUrl,
					item.CreatedAt, item.UpdatedAt, item.DeletedAt,
				)
				require.NoError(t, err)

				if item.ISBN != nil {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO item_isbns (item_id, isbn) VALUES (?, ?)`,
						item.ID, *item.ISBN,
					)
					require.NoError(t, err)
				}

				for _, tag := range item.Tags {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO tags (item_id, name) VALUES (?, ?)`,
						item.ID, tag,
					)
					require.NoError(t, err)
				}
			}

			input := domain.Item{
				ID:          tc.id,
				Name:        "更新後",
				Description: "新しい説明",
				ImgUrl:      "https://example.com/new.jpg",
				ISBN:        tc.isbn,
				Tags:        tc.tags,
			}

			var got *domain.Item
			err := NewTxManager(db, newItemForTest).WithinTx(t.Context(), func(items domain.ItemRepository) error {
				var err error
				got, err = items.Update(t.Context(), input)
				return err
			})

			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.Nil(t, got)
				if tc.seed != nil && tc.seed.DeletedAt == nil {
					saved, err := repo.GetByID(t.Context(), tc.id)
					require.NoError(t, err)
					assert.Equal(t, tc.seed, saved)
				}
				return
			}

			require.NotNil(t, got)
			assert.True(t, got.UpdatedAt.After(tc.seed.UpdatedAt))

			want := input
			want.ISBN = tc.wantISBN
			want.Tags = tc.wantTags
			want.CreatedAt = tc.seed.CreatedAt
			want.UpdatedAt = got.UpdatedAt
			assert.Equal(t, &want, got)

			saved, err := repo.GetByID(t.Context(), tc.id)
			require.NoError(t, err)
			assert.Equal(t, &want, saved)
		})
	}
}

func TestItemRepositoryGetDetailByID(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	now := time.Date(2020, 1, 1, 12, 0, 0, 123456000, jst)
	book := domain.Item{
		ID:          1,
		Name:        "本",
		Description: "説明",
		ImgUrl:      "https://example.com/book.jpg",
		ISBN:        new("9784041026403"),
		Tags:        []string{"Go", "入門"},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	deletedBook := book
	deletedBook.DeletedAt = &now

	tests := []struct {
		name    string
		seed    *domain.Item
		setup   func(t *testing.T)
		id      int
		want    *domain.ItemDetail
		wantErr error
	}{
		{
			name: "success: item without comments, likes or ownerships",
			seed: &book,
			id:   1,
			want: &domain.ItemDetail{
				Item: &book,
			},
		},
		{
			name: "success: only related records and visible comments",
			seed: &book,
			setup: func(t *testing.T) {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO items (id, name, description, img_url, created_at, updated_at)
					VALUES (2, '別の本', '', '', ?, ?)`, now, now)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO comments (id, item_id, user_id, text, created_at, updated_at, deleted_at)
					VALUES
						(1, 1, 'alice', '便利', ?, ?, NULL),
						(2, 1, 'bob', '削除済み', ?, ?, ?),
						(3, 2, 'alice', '別の本', ?, ?, NULL)`,
					now, now, now, now, now, now, now,
				)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO likes (item_id, user_id)
					VALUES (1, 'alice'), (1, 'bob'), (2, 'other')`)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
					VALUES
						(1, 'group', 'traP', 2, 'approval_required', '部室'),
						(2, 'user', 'bob', 1, 'immediate', '')`)
				require.NoError(t, err)
			},
			id: 1,
			want: &domain.ItemDetail{
				Item: &book,
				Comments: []*domain.Comment{
					{
						ID:        1,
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
						UserID: "alice",
					},
					{
						ItemID: 1,
						UserID: "bob",
					},
				},
				Ownerships: []*domain.OwnershipDetail{
					{
						Ownership: &domain.Ownership{
							Key: domain.OwnershipKey{
								ItemID:    1,
								OwnerKind: domain.OwnerGroup,
								OwnerID:   "traP",
							},
							Quantity: 2,
							Policy:   domain.ApprovalRequired,
							Memo:     "部室",
						},
					},
				},
			},
		},
		{
			name:    "failure: missing item",
			id:      1,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: deleted item",
			seed:    &deletedBook,
			id:      1,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setupTestDB(t)

			if item := tc.seed; item != nil {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
					VALUES (?, ?, ?, ?, ?, ?, ?)`,
					item.ID, item.Name, item.Description, item.ImgUrl,
					item.CreatedAt, item.UpdatedAt, item.DeletedAt,
				)
				require.NoError(t, err)

				if item.ISBN != nil {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO item_isbns (item_id, isbn) VALUES (?, ?)`,
						item.ID, *item.ISBN,
					)
					require.NoError(t, err)
				}

				for _, tag := range item.Tags {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO tags (item_id, name) VALUES (?, ?)`,
						item.ID, tag,
					)
					require.NoError(t, err)
				}
			}

			if tc.setup != nil {
				tc.setup(t)
			}

			var got *domain.ItemDetail
			err := NewTxManager(db, newItemForTest).WithinReadOnlyTx(t.Context(), func(items domain.ItemRepository) error {
				var err error
				got, err = items.GetDetailByID(t.Context(), tc.id)
				return err
			})

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestItemRepositoryDelete(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	now := time.Date(2020, 1, 1, 12, 0, 0, 123456000, jst)
	book := domain.Item{
		ID:          1,
		Name:        "本",
		Description: "説明",
		ImgUrl:      "https://example.com/book.jpg",
		ISBN:        new("9784041026403"),
		Tags:        []string{"Go", "入門"},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	deletedBook := book
	deletedBook.DeletedAt = &now

	tests := []struct {
		name        string
		seed        *domain.Item
		setup       func(t *testing.T)
		id          int
		wantLoan    domain.TransactionStatus
		wantRequest domain.RequestStatus
		wantErr     error
	}{
		{
			name: "success: soft delete unused item",
			seed: &book,
			id:   1,
		},
		{
			name: "success: retain returned loan and rejected request",
			seed: &book,
			setup: func(t *testing.T) {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
					VALUES (?, 'user', 'alice', 1, 'immediate', '')`, book.ID)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO transactions (
						id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
						due_at, borrow_in_club_room, status, checked_out_at, returned_at, return_message
					) VALUES (
						UUID(), ?, 'user', 'alice', 'bob', 1, '読書',
						?, FALSE, 'returned', ?, ?, ''
					)`, book.ID, now.AddDate(0, 0, 1), now, now.Add(time.Hour))
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
					VALUES (?, 'group', 'traP', 2, 'approval_required', '')`, book.ID)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO transaction_requests (
						id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
						due_at, borrow_in_club_room, status, created_at, decided_at, decided_by, reply_message
					) VALUES (
						UUID(), ?, 'group', 'traP', 'bob', 1, '読書',
						?, FALSE, 'rejected', ?, ?, 'alice', ''
					)`, book.ID, now.AddDate(0, 0, 1), now, now.Add(time.Hour))
				require.NoError(t, err)
			},
			id:          1,
			wantLoan:    domain.Returned,
			wantRequest: domain.Rejected,
		},
		{
			name:    "failure: missing item",
			id:      1,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: already deleted",
			seed:    &deletedBook,
			id:      1,
			wantErr: domain.ErrNotFound,
		},
		{
			name: "failure: active loan",
			seed: &book,
			setup: func(t *testing.T) {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
					VALUES (?, 'user', 'alice', 1, 'immediate', '')`, book.ID)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO transactions (
						id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
						due_at, borrow_in_club_room, status, checked_out_at, returned_at, return_message
					) VALUES (
						UUID(), ?, 'user', 'alice', 'bob', 1, '読書',
						?, FALSE, 'borrowed', ?, NULL, ''
					)`, book.ID, now.AddDate(0, 0, 1), now)
				require.NoError(t, err)
			},
			id:       1,
			wantLoan: domain.Borrowed,
			wantErr:  domain.ErrOwnershipInUse,
		},
		{
			name: "failure: pending request",
			seed: &book,
			setup: func(t *testing.T) {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
					VALUES (?, 'group', 'traP', 2, 'approval_required', '')`, book.ID)
				require.NoError(t, err)

				_, err = db.ExecContext(t.Context(), `
					INSERT INTO transaction_requests (
						id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
						due_at, borrow_in_club_room, status, created_at, decided_at, decided_by, reply_message
					) VALUES (
						UUID(), ?, 'group', 'traP', 'bob', 1, '読書',
						?, FALSE, 'pending', ?, NULL, NULL, ''
					)`, book.ID, now.AddDate(0, 0, 1), now)
				require.NoError(t, err)
			},
			id:          1,
			wantRequest: domain.Pending,
			wantErr:     domain.ErrOwnershipInUse,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewItemRepository(setupTestDB(t))

			if item := tc.seed; item != nil {
				_, err := db.ExecContext(t.Context(), `
					INSERT INTO items (id, name, description, img_url, created_at, updated_at, deleted_at)
					VALUES (?, ?, ?, ?, ?, ?, ?)`,
					item.ID, item.Name, item.Description, item.ImgUrl,
					item.CreatedAt, item.UpdatedAt, item.DeletedAt,
				)
				require.NoError(t, err)

				if item.ISBN != nil {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO item_isbns (item_id, isbn) VALUES (?, ?)`,
						item.ID, *item.ISBN,
					)
					require.NoError(t, err)
				}

				for _, tag := range item.Tags {
					_, err := db.ExecContext(t.Context(), `
						INSERT INTO tags (item_id, name) VALUES (?, ?)`,
						item.ID, tag,
					)
					require.NoError(t, err)
				}
			}

			if tc.setup != nil {
				tc.setup(t)
			}

			manager := NewTxManager(db, newItemForTest)
			err := manager.WithinTx(t.Context(), func(items domain.ItemRepository) error {
				return items.Delete(t.Context(), tc.id)
			})

			require.ErrorIs(t, err, tc.wantErr)
			if tc.seed == nil {
				return
			}

			var deleted bool
			err = db.QueryRowContext(t.Context(), "SELECT deleted_at IS NOT NULL FROM items WHERE id = ?", tc.id).Scan(&deleted)
			require.NoError(t, err)
			assert.Equal(t, tc.seed.DeletedAt != nil || tc.wantErr == nil, deleted)

			got, err := repo.GetByID(t.Context(), tc.id)
			if deleted {
				assert.ErrorIs(t, err, domain.ErrNotFound)
				err = manager.WithinTx(t.Context(), func(items domain.ItemRepository) error {
					return items.Delete(t.Context(), tc.id)
				})
				assert.ErrorIs(t, err, domain.ErrNotFound)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.seed, got)
			}

			if tc.wantLoan != "" {
				var status domain.TransactionStatus
				err := db.QueryRowContext(t.Context(), "SELECT status FROM transactions WHERE item_id = ?", tc.id).Scan(&status)
				require.NoError(t, err)
				assert.Equal(t, tc.wantLoan, status)
			}

			if tc.wantRequest != "" {
				var status domain.RequestStatus
				err := db.QueryRowContext(t.Context(), "SELECT status FROM transaction_requests WHERE item_id = ?", tc.id).Scan(&status)
				require.NoError(t, err)
				assert.Equal(t, tc.wantRequest, status)
			}
		})
	}
}
