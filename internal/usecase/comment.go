package usecase

import (
	"context"

	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

type CommentUseCase interface {
	CreateComment(ctx context.Context, comment domain.Comment) (*domain.Comment, error)
}

type commentUseCase struct {
	txManager domain.TxManager[domain.CommentRepository]
}

func NewCommentUseCase(txManager domain.TxManager[domain.CommentRepository]) CommentUseCase {
	return &commentUseCase{txManager: txManager}
}

func (u *commentUseCase) CreateComment(ctx context.Context, comment domain.Comment) (*domain.Comment, error) {
	userID, ok := auth.GetUserID(ctx)
	if !ok || userID == "" {
		return nil, domain.ErrForbidden
	}
	if comment.UserID != "" && comment.UserID != userID {
		return nil, domain.ErrForbidden
	}

	if comment.ItemID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	comment.UserID = userID

	var created *domain.Comment
	err := u.txManager.WithinTx(ctx, func(comments domain.CommentRepository) error {
		var err error
		created, err = comments.Create(ctx, comment)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}
