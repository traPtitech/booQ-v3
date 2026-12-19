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
	itemRepo domain.ItemRepository
}

func NewItemUseCase(itemRepo domain.ItemRepository) ItemUseCase {
	return &itemUseCase{itemRepo: itemRepo}
}

func (u *itemUseCase) CreateItem(ctx context.Context, item domain.Item) (*domain.Item, error) {
	item.Tags = uniqueTags(item.Tags)

	return u.itemRepo.Create(ctx, item)
}

func (u *itemUseCase) GetItemDetailByID(ctx context.Context, id int) (*domain.ItemDetail, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	return u.itemRepo.GetDetailByID(ctx, id)
}

func (u *itemUseCase) UpdateItem(ctx context.Context, item domain.Item) (*domain.Item, error) {
	if item.ID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	item.Tags = uniqueTags(item.Tags)

	return u.itemRepo.Update(ctx, item)
}

func (u *itemUseCase) DeleteItem(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.ErrInvalidItemID
	}

	return u.itemRepo.Delete(ctx, id)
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
