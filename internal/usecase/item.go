package usecase

import (
	"context"

	"github.com/traPtitech/booQ-v3/internal/domain"
)

type ItemUseCase interface {
	CreateItem(ctx context.Context, item domain.Item) (*domain.Item, error)
	GetItemDetailByID(ctx context.Context, id int) (*domain.ItemDetail, error)
	UpdateItem(ctx context.Context, item domain.Item) (*domain.Item, error)
	DeleteItem(ctx context.Context, id int) error
}

type itemUseCase struct {
	txManager domain.TxManager[domain.ItemRepository]
}

func NewItemUseCase(txManager domain.TxManager[domain.ItemRepository]) ItemUseCase {
	return &itemUseCase{txManager: txManager}
}

func (u *itemUseCase) CreateItem(ctx context.Context, item domain.Item) (*domain.Item, error) {
	item.Tags = uniqueTags(item.Tags)

	var created *domain.Item
	err := u.txManager.WithinTx(ctx, func(items domain.ItemRepository) error {
		var err error
		created, err = items.Create(ctx, item)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (u *itemUseCase) GetItemDetailByID(ctx context.Context, id int) (*domain.ItemDetail, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	var detail *domain.ItemDetail
	err := u.txManager.WithinReadOnlyTx(ctx, func(items domain.ItemRepository) error {
		var err error
		detail, err = items.GetDetailByID(ctx, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	return detail, nil
}

func (u *itemUseCase) UpdateItem(ctx context.Context, item domain.Item) (*domain.Item, error) {
	if item.ID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	item.Tags = uniqueTags(item.Tags)

	var updated *domain.Item
	err := u.txManager.WithinTx(ctx, func(items domain.ItemRepository) error {
		var err error
		updated, err = items.Update(ctx, item)
		return err
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (u *itemUseCase) DeleteItem(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.ErrInvalidItemID
	}

	return u.txManager.WithinTx(ctx, func(items domain.ItemRepository) error {
		return items.Delete(ctx, id)
	})
}

func uniqueTags(tags []string) []string {
	if len(tags) < 2 {
		return tags
	}

	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))

	for _, tag := range tags {
		if _, exists := seen[tag]; exists {
			continue
		}

		seen[tag] = struct{}{}
		result = append(result, tag)
	}

	return result
}
