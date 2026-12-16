package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/nullable"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
)

func (h handler) PostItem(ctx echo.Context) error {
	var req openapi.PostItemJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	item := toDomainItem(req)

	created, err := h.items.CreateItem(ctx.Request().Context(), item)
	if err != nil {
		return itemError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIItem(created))
}

func (h handler) GetItemDetail(ctx echo.Context, itemID int) error {
	detail, err := h.items.GetItemDetailByID(ctx.Request().Context(), itemID)
	if err != nil {
		return itemError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIItemDetail(detail))
}

func (h handler) PatchItem(ctx echo.Context, itemID int) error {
	var req openapi.PatchItemJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	item := toDomainItem(req)

	item.ID = itemID

	updated, err := h.items.UpdateItem(ctx.Request().Context(), item)
	if err != nil {
		return itemError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIItem(updated))
}

func (h handler) DeleteItem(ctx echo.Context, itemID int) error {
	if err := h.items.DeleteItem(ctx.Request().Context(), itemID); err != nil {
		return itemError(err)
	}

	return ctx.NoContent(http.StatusOK)
}

func itemError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound).SetInternal(err)
	case errors.Is(err, domain.ErrInvalidItemID),
		errors.Is(err, domain.ErrOwnershipInUse):
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	default:
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
}

func toDomainItem(req openapi.ItemPostRequest) domain.Item {
	item := domain.Item{
		Name:        req.Name,
		Description: req.Description,
		ImgUrl:      req.ImgUrl,
		ISBN:        req.Isbn,
	}

	if req.Tags != nil {
		item.Tags = *req.Tags
	}

	return item
}

func toOpenAPIItem(item *domain.Item) openapi.Item {
	tags := item.Tags
	if tags == nil {
		tags = []string{}
	}

	return openapi.Item{
		Id:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		ImgUrl:      item.ImgUrl,
		Isbn:        item.ISBN,
		Tags:        &tags,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		DeletedAt:   nullable.NewNullNullable[time.Time](),
	}
}

func toOpenAPIItemDetail(detail *domain.ItemDetail) openapi.ItemDetail {
	item := toOpenAPIItem(detail.Item)

	comments := make([]openapi.Comment, 0, len(detail.Comments))
	for _, comment := range detail.Comments {
		comments = append(comments, openapi.Comment{
			Id:        &comment.ID,
			ItemId:    &comment.ItemID,
			UserId:    &comment.UserID,
			Content:   &comment.Text,
			CreatedAt: &comment.CreatedAt,
			UpdatedAt: &comment.UpdatedAt,
			DeletedAt: nullable.NewNullNullable[time.Time](),
		})
	}

	likes := make([]openapi.Like, 0, len(detail.Likes))
	for _, like := range detail.Likes {
		likes = append(likes, openapi.Like{
			ItemId: &like.ItemID,
			UserId: &like.UserID,
		})
	}

	ownerships := make([]openapi.Ownership, 0, len(detail.Ownerships))
	for _, owner := range detail.Ownerships {
		ownership := owner.Ownership
		kind := openapi.OwnershipOwnerKind(ownership.Key.OwnerKind)
		policy := openapi.OwnershipPolicy(ownership.Policy)

		ownerships = append(ownerships, openapi.Ownership{
			ItemId:      &ownership.Key.ItemID,
			OwnerId:     &ownership.Key.OwnerID,
			OwnerKind:   &kind,
			Quantity:    &ownership.Quantity,
			Policy:      &policy,
			Description: &ownership.Memo,
		})
	}

	return openapi.ItemDetail{
		Id:          item.Id,
		Name:        item.Name,
		Description: item.Description,
		ImgUrl:      item.ImgUrl,
		Isbn:        item.Isbn,
		Tags:        item.Tags,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		DeletedAt:   item.DeletedAt,
		Comments:    &comments,
		Likes:       &likes,
		Ownerships:  &ownerships,
	}
}
