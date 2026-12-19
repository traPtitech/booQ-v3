package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
)

func (h handler) PostOwnership(ctx echo.Context, itemID int) error {
	if h.ownershipUseCase == nil {
		return echo.ErrNotImplemented
	}

	var req openapi.PostOwnershipJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	ownership, err := toDomainOwnership(domain.OwnershipKey{
		ItemID: itemID,
	}, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	created, err := h.ownershipUseCase.CreateOwnership(ctx.Request().Context(), ownership)
	if err != nil {
		return ownershipError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIOwnership(created))
}

func (h handler) PatchOwnership(ctx echo.Context, itemID int, params openapi.PatchOwnershipParams) error {
	if h.ownershipUseCase == nil {
		return echo.ErrNotImplemented
	}

	key, err := toDomainOwnershipKey(itemID, params.OwnerKind, params.OwnerId)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	var req openapi.PatchOwnershipJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	ownership, err := toDomainOwnership(key, req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	updated, err := h.ownershipUseCase.UpdateOwnership(ctx.Request().Context(), key, ownership)
	if err != nil {
		return ownershipError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIOwnership(updated))
}

func (h handler) DeleteOwnership(ctx echo.Context, itemID int, params openapi.DeleteOwnershipParams) error {
	if h.ownershipUseCase == nil {
		return echo.ErrNotImplemented
	}

	key, err := toDomainOwnershipKey(itemID, params.OwnerKind, params.OwnerId)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	}

	if err := h.ownershipUseCase.DeleteOwnership(ctx.Request().Context(), key); err != nil {
		return ownershipError(err)
	}

	return ctx.NoContent(http.StatusOK)
}

func ownershipError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound).SetInternal(err)
	case errors.Is(err, domain.ErrInvalidItemID),
		errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrInsufficientQuantity),
		errors.Is(err, domain.ErrOwnerChangeNotAllowed),
		errors.Is(err, domain.ErrOwnershipInUse),
		errors.Is(err, domain.ErrOwnershipAlreadyExists):
		return echo.NewHTTPError(http.StatusBadRequest).SetInternal(err)
	default:
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
}

func toDomainOwnershipKey(itemID int, ownerKind, ownerID string) (domain.OwnershipKey, error) {
	if itemID <= 0 {
		return domain.OwnershipKey{}, domain.ErrInvalidItemID
	}
	if ownerID == "" {
		return domain.OwnershipKey{}, errors.New("ownerId is required")
	}

	kind, err := domain.ParseOwnerKind(ownerKind)
	if err != nil {
		return domain.OwnershipKey{}, err
	}

	return domain.OwnershipKey{
		ItemID:    itemID,
		OwnerKind: kind,
		OwnerID:   ownerID,
	}, nil
}

func toDomainOwnership(key domain.OwnershipKey, req openapi.Ownership) (domain.Ownership, error) {
	if req.ItemId != nil && *req.ItemId != key.ItemID {
		return domain.Ownership{}, domain.ErrInvalidItemID
	}
	if req.Quantity == nil {
		return domain.Ownership{}, domain.ErrInvalidQuantity
	}
	if req.Policy == nil {
		return domain.Ownership{}, domain.ErrInvalidPolicy
	}

	ownerKind := string(key.OwnerKind)
	ownerID := key.OwnerID
	if req.OwnerKind != nil {
		ownerKind = string(*req.OwnerKind)
	}
	if req.OwnerId != nil {
		ownerID = *req.OwnerId
	}

	key, err := toDomainOwnershipKey(key.ItemID, ownerKind, ownerID)
	if err != nil {
		return domain.Ownership{}, err
	}

	policy, err := domain.ParseLendingPolicy(string(*req.Policy))
	if err != nil {
		return domain.Ownership{}, err
	}

	ownership := domain.Ownership{
		Key:      key,
		Quantity: *req.Quantity,
		Policy:   policy,
	}
	if req.Description != nil {
		ownership.Memo = *req.Description
	}

	return ownership, nil
}

func toOpenAPIOwnership(ownership *domain.Ownership) openapi.Ownership {
	kind := openapi.OwnershipOwnerKind(ownership.Key.OwnerKind)
	policy := openapi.OwnershipPolicy(ownership.Policy)

	return openapi.Ownership{
		ItemId:      &ownership.Key.ItemID,
		OwnerId:     &ownership.Key.OwnerID,
		OwnerKind:   &kind,
		Quantity:    &ownership.Quantity,
		Policy:      &policy,
		Description: &ownership.Memo,
	}
}
