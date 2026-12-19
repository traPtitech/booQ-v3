package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestFileRepositoryCreate(t *testing.T) {
	tests := []struct {
		name      string
		id        uuid.UUID
		duplicate bool
		wantErr   bool
	}{
		{
			name: "success: generate ID",
		},
		{
			name: "success: preserve supplied ID",
			id:   uuid.New(),
		},
		{
			name:      "failure: duplicate ID",
			id:        uuid.New(),
			duplicate: true,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			repo := NewFileRepository(db)

			file := domain.File{
				ID:       tc.id,
				Name:     "image.jpg",
				MimeType: "image/jpeg",
			}
			if tc.duplicate {
				_, err := repo.Create(&file)
				require.NoError(t, err)
			}

			created, err := repo.Create(&file)
			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, created)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, created)
			assert.NotEqual(t, uuid.Nil, created.ID)
			if tc.id != uuid.Nil {
				assert.Equal(t, tc.id, created.ID)
			}
			assert.False(t, created.CreatedAt.IsZero())
			assert.Equal(t, file.Name, created.Name)
			assert.Equal(t, file.MimeType, created.MimeType)

			saved, err := repo.GetByID(created.ID)
			require.NoError(t, err)
			assert.Equal(t, created.ID, saved.ID)
			assert.Equal(t, created.Name, saved.Name)
			assert.Equal(t, created.MimeType, saved.MimeType)
			assert.True(t, created.CreatedAt.Equal(saved.CreatedAt))
		})
	}
}

func TestFileRepositoryGetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewFileRepository(db)

	jst, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	file := &domain.File{
		ID:        uuid.New(),
		Name:      "image.jpg",
		MimeType:  "image/jpeg",
		CreatedAt: time.Date(2026, 1, 1, 10, 0, 0, 123456000, jst),
	}
	_, err = db.ExecContext(t.Context(),
		"INSERT INTO files (id, name, mime_type, created_at) VALUES (?, ?, ?, ?)",
		file.ID.String(), file.Name, file.MimeType, file.CreatedAt,
	)
	require.NoError(t, err)

	tests := []struct {
		name    string
		id      uuid.UUID
		want    *domain.File
		wantErr error
	}{
		{
			name: "success: get metadata",
			id:   file.ID,
			want: file,
		},
		{
			name:    "failure: unknown ID",
			id:      uuid.New(),
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.GetByID(tc.id)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
