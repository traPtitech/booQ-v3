package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type commentRepository struct {
	q *sqlc.Queries
}

func NewCommentRepository(db sqlc.DBTX) domain.CommentRepository {
	return &commentRepository{q: sqlc.New(db)}
}

func (r *commentRepository) Create(ctx context.Context, comment domain.Comment) (*domain.Comment, error) {
	itemID, err := r.q.LockItemForShare(ctx, int64(comment.ItemID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	now := time.Now()
	result, err := r.q.CreateComment(ctx, sqlc.CreateCommentParams{
		ItemID:    itemID,
		UserID:    comment.UserID,
		Text:      comment.Text,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	createdComment, err := r.q.GetCommentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toDomainComment(createdComment), nil
}

func toDomainComment(row sqlc.Comment) *domain.Comment {
	return &domain.Comment{
		ID:        int(row.ID),
		ItemID:    int(row.ItemID),
		UserID:    row.UserID,
		Text:      row.Text,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
