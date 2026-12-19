package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type fileRepository struct {
	q *sqlc.Queries
}

func NewFileRepository(db sqlc.DBTX) domain.FileRepository {
	return &fileRepository{q: sqlc.New(db)}
}

func (r *fileRepository) Create(file *domain.File) (*domain.File, error) {
	created := *file
	if created.ID == uuid.Nil {
		created.ID = uuid.New()
	}
	created.CreatedAt = time.Now().Truncate(time.Microsecond)

	err := r.q.CreateFile(context.Background(), sqlc.CreateFileParams{
		ID:        created.ID.String(),
		Name:      created.Name,
		MimeType:  created.MimeType,
		CreatedAt: created.CreatedAt,
	})
	if err != nil {
		return nil, err
	}

	return &created, nil
}

func (r *fileRepository) GetByID(id uuid.UUID) (*domain.File, error) {
	row, err := r.q.GetFile(context.Background(), id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &domain.File{
		ID:        id,
		Name:      row.Name,
		MimeType:  row.MimeType,
		CreatedAt: row.CreatedAt,
	}, nil
}
