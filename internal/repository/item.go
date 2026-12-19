package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type itemRepository struct {
	q *sqlc.Queries
}

func NewItemRepository(db *sql.DB) domain.ItemRepository {
	return &itemRepository{q: sqlc.New(db)}
}

func NewItemTxManager(db *sql.DB) domain.TxManager[domain.ItemRepository] {
	return &txManager[domain.ItemRepository]{
		db: db,
		repositories: func(q *sqlc.Queries) domain.ItemRepository {
			return &itemRepository{q: q}
		},
	}
}

func (r *itemRepository) GetByID(ctx context.Context, id int) (*domain.Item, error) {
	row, err := r.q.GetItemByID(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	tags, err := r.q.ListItemTags(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return toDomainItem(row, tags), nil
}

func (r *itemRepository) GetDetailByID(ctx context.Context, id int) (*domain.ItemDetail, error) {
	row, err := r.q.GetItemByID(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	tags, err := r.q.ListItemTags(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	comments, err := r.q.ListItemComments(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	likes, err := r.q.ListItemLikes(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	ownerships, err := r.q.ListItemOwnerships(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return toDomainItemDetail(row, tags, comments, likes, ownerships), nil
}

func (r *itemRepository) Create(ctx context.Context, item domain.Item) (*domain.Item, error) {
	now := time.Now()

	result, err := r.q.CreateItem(ctx, sqlc.CreateItemParams{
		Name:        item.Name,
		Description: item.Description,
		ImgUrl:      item.ImgUrl,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	if item.ISBN != nil && *item.ISBN != "" {
		err = r.q.SetItemISBN(ctx, sqlc.SetItemISBNParams{
			ItemID: id,
			Isbn:   *item.ISBN,
		})
		if err != nil {
			return nil, err
		}
	}

	for _, tag := range item.Tags {
		err := r.q.CreateItemTag(ctx, sqlc.CreateItemTagParams{
			ItemID: id,
			Name:   tag,
		})
		if err != nil {
			return nil, err
		}
	}

	return r.GetByID(ctx, int(id))
}

func (r *itemRepository) Update(ctx context.Context, item domain.Item) (*domain.Item, error) {
	id, err := r.q.LockItem(ctx, int64(item.ID))
	if err != nil {
		return nil, err
	}

	err = r.q.UpdateItem(ctx, sqlc.UpdateItemParams{
		ID:          id,
		Name:        item.Name,
		Description: item.Description,
		ImgUrl:      item.ImgUrl,
		UpdatedAt:   time.Now(),
	})
	if err != nil {
		return nil, err
	}

	switch {
	case item.ISBN != nil && *item.ISBN == "":
		if err := r.q.DeleteItemISBN(ctx, id); err != nil {
			return nil, err
		}
	case item.ISBN != nil:
		err = r.q.SetItemISBN(ctx, sqlc.SetItemISBNParams{
			ItemID: id,
			Isbn:   *item.ISBN,
		})
		if err != nil {
			return nil, err
		}
	}

	if item.Tags != nil {
		if err := r.q.DeleteItemTags(ctx, id); err != nil {
			return nil, err
		}
	}

	for _, tag := range item.Tags {
		err := r.q.CreateItemTag(ctx, sqlc.CreateItemTagParams{
			ItemID: id,
			Name:   tag,
		})
		if err != nil {
			return nil, err
		}
	}

	return r.GetByID(ctx, int(id))
}

func (r *itemRepository) Delete(ctx context.Context, id int) error {
	itemID, err := r.q.LockItem(ctx, int64(id))
	if err != nil {
		return err
	}

	if _, err := r.q.LockItemOwnerships(ctx, itemID); err != nil {
		return err
	}

	inUse, err := r.q.IsItemInUse(ctx, sqlc.IsItemInUseParams{ItemID: itemID})
	if err != nil {
		return err
	}

	if inUse.Bool {
		return domain.ErrOwnershipInUse
	}

	now := time.Now()

	return r.q.DeleteItem(ctx, sqlc.DeleteItemParams{
		ID: itemID,
		DeletedAt: sql.NullTime{
			Time:  now,
			Valid: true,
		},
		UpdatedAt: now,
	})
}

func toDomainItem(row sqlc.GetItemByIDRow, tags []string) *domain.Item {
	item := &domain.Item{
		ID:          int(row.ID),
		Name:        row.Name,
		Description: row.Description,
		ImgUrl:      row.ImgUrl,
		Tags:        tags,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}

	if row.Isbn.Valid {
		item.ISBN = &row.Isbn.String
	}

	return item
}

func toDomainItemDetail(
	row sqlc.GetItemByIDRow,
	tags []string,
	comments []sqlc.Comment,
	likes []sqlc.Like,
	ownerships []sqlc.Ownership,
) *domain.ItemDetail {
	detail := &domain.ItemDetail{
		Item: toDomainItem(row, tags),
	}

	for _, comment := range comments {
		detail.Comments = append(detail.Comments, toDomainComment(comment))
	}

	for _, like := range likes {
		detail.Likes = append(detail.Likes, toDomainLike(like))
	}

	for _, ownership := range ownerships {
		detail.Ownerships = append(detail.Ownerships, &domain.OwnershipDetail{
			Ownership: toDomainOwnership(ownership),
		})
	}

	return detail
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

func toDomainLike(row sqlc.Like) *domain.Like {
	return &domain.Like{
		ItemID: int(row.ItemID),
		UserID: row.UserID,
	}
}
