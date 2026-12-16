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
	db *sql.DB
}

func NewItemRepository(db *sql.DB) domain.ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) GetByID(ctx context.Context, id int) (*domain.Item, error) {
	q := sqlc.New(r.db)

	row, err := q.GetItemByID(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	tags, err := q.ListItemTags(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return toDomainItem(row, tags), nil
}

func (r *itemRepository) GetDetailByID(ctx context.Context, id int) (*domain.ItemDetail, error) {
	var detail *domain.ItemDetail

	err := withTx(ctx, r.db, &sql.TxOptions{ReadOnly: true}, func(q *sqlc.Queries) error {
		row, err := q.GetItemByID(ctx, int64(id))
		if err != nil {
			return err
		}

		tags, err := q.ListItemTags(ctx, row.ID)
		if err != nil {
			return err
		}

		comments, err := q.ListItemComments(ctx, row.ID)
		if err != nil {
			return err
		}

		likes, err := q.ListItemLikes(ctx, row.ID)
		if err != nil {
			return err
		}

		ownerships, err := q.ListItemOwnerships(ctx, row.ID)
		if err != nil {
			return err
		}

		detail = toDomainItemDetail(row, tags, comments, likes, ownerships)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return detail, nil
}

func (r *itemRepository) Create(ctx context.Context, item domain.Item) (*domain.Item, error) {
	var created *domain.Item

	err := withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		now := time.Now()

		result, err := q.CreateItem(ctx, sqlc.CreateItemParams{
			Name:        item.Name,
			Description: item.Description,
			ImgUrl:      item.ImgUrl,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
		if err != nil {
			return err
		}

		id, err := result.LastInsertId()
		if err != nil {
			return err
		}

		if item.ISBN != nil && *item.ISBN != "" {
			err = q.SetItemISBN(ctx, sqlc.SetItemISBNParams{
				ItemID: id,
				Isbn:   *item.ISBN,
			})
			if err != nil {
				return err
			}
		}

		for _, tag := range item.Tags {
			err := q.CreateItemTag(ctx, sqlc.CreateItemTagParams{
				ItemID: id,
				Name:   tag,
			})
			if err != nil {
				return err
			}
		}

		row, err := q.GetItemByID(ctx, id)
		if err != nil {
			return err
		}

		tags, err := q.ListItemTags(ctx, id)
		if err != nil {
			return err
		}

		created = toDomainItem(row, tags)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *itemRepository) Update(ctx context.Context, item domain.Item) (*domain.Item, error) {
	var updated *domain.Item

	err := withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		id, err := q.LockItem(ctx, int64(item.ID))
		if err != nil {
			return err
		}

		err = q.UpdateItem(ctx, sqlc.UpdateItemParams{
			ID:          id,
			Name:        item.Name,
			Description: item.Description,
			ImgUrl:      item.ImgUrl,
			UpdatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}

		switch {
		case item.ISBN != nil && *item.ISBN == "":
			if err := q.DeleteItemISBN(ctx, id); err != nil {
				return err
			}
		case item.ISBN != nil:
			err = q.SetItemISBN(ctx, sqlc.SetItemISBNParams{
				ItemID: id,
				Isbn:   *item.ISBN,
			})
			if err != nil {
				return err
			}
		}

		if item.Tags != nil {
			if err := q.DeleteItemTags(ctx, id); err != nil {
				return err
			}
		}

		for _, tag := range item.Tags {
			err := q.CreateItemTag(ctx, sqlc.CreateItemTagParams{
				ItemID: id,
				Name:   tag,
			})
			if err != nil {
				return err
			}
		}

		row, err := q.GetItemByID(ctx, id)
		if err != nil {
			return err
		}

		tags, err := q.ListItemTags(ctx, id)
		if err != nil {
			return err
		}

		updated = toDomainItem(row, tags)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (r *itemRepository) Delete(ctx context.Context, id int) error {
	return withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		itemID, err := q.LockItem(ctx, int64(id))
		if err != nil {
			return err
		}

		// 貸出・申請が参照する所有行もロックしてから利用状況を確認する。
		if _, err := q.LockItemOwnerships(ctx, itemID); err != nil {
			return err
		}

		inUse, err := q.IsItemInUse(ctx, sqlc.IsItemInUseParams{ItemID: itemID})
		if err != nil {
			return err
		}

		if inUse.Bool {
			return domain.ErrOwnershipInUse
		}

		now := time.Now()

		return q.DeleteItem(ctx, sqlc.DeleteItemParams{
			ID: itemID,
			DeletedAt: sql.NullTime{
				Time:  now,
				Valid: true,
			},
			UpdatedAt: now,
		})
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

func toDomainOwnership(row sqlc.Ownership) *domain.Ownership {
	return &domain.Ownership{
		Key: domain.OwnershipKey{
			ItemID:    int(row.ItemID),
			OwnerKind: domain.OwnerKind(row.OwnerKind),
			OwnerID:   row.OwnerID,
		},
		Quantity: int(row.Quantity),
		Policy:   domain.LendingPolicy(row.Policy),
		Memo:     row.Memo,
	}
}
