package domain

import (
	"context"
	"time"
)

type Item struct {
	ID          int
	Name        string
	Description string
	ImgUrl      string
	ISBN        *string
	Tags        []string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type ItemSearchQuery struct {
	Name       string
	Owner      *OwnerRef
	BorrowerID string
	Limit      int
	Offset     int
	Tag        []string
	TagExclude []string
	SortBy     string
}

type ItemDetail struct {
	Item       *Item
	Comments   []*Comment
	Likes      []*Like
	Ownerships []*OwnershipDetail
}

type OwnershipDetail struct {
	Ownership    *Ownership
	Requests     []*TransactionRequest
	Transactions []*Transaction
}

type ItemRepository interface {
	GetByID(ctx context.Context, id int) (*Item, error)
	GetDetailByID(ctx context.Context, id int) (*ItemDetail, error)
	Create(ctx context.Context, item Item) (*Item, error)
	// Update は ISBN・Tags が nil なら既存値を維持し、空文字・空配列なら削除する。
	Update(ctx context.Context, item Item) (*Item, error)
	Delete(ctx context.Context, id int) error
}

type ItemSearchRepository interface {
	Search(query ItemSearchQuery) ([]*ItemDetail, error)
}

type ItemBatchRepository interface {
	CreateBatch(items []*Item) ([]*Item, error)
}
