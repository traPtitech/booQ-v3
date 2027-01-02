package domain

import (
	"context"
	"time"
)

type Comment struct {
	ID        int
	ItemID    int
	UserID    string
	Text      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type CommentRepository interface {
	Create(ctx context.Context, comment Comment) (*Comment, error)
}
