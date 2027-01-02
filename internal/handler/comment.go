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

func (h handler) PostComment(ctx echo.Context, itemID int) error {
	var req openapi.PostCommentJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	comment, err := toDomainComment(itemID, req)
	if err != nil {
		return err
	}

	created, err := h.commentUseCase.CreateComment(ctx.Request().Context(), comment)
	if err != nil {
		return commentError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIComment(created))
}

func toDomainComment(itemID int, req openapi.PostCommentJSONRequestBody) (domain.Comment, error) {
	if itemID <= 0 {
		return domain.Comment{}, echo.NewHTTPError(http.StatusBadRequest, "不正なitemIDです")
	}

	return domain.Comment{
		ItemID: itemID,
		Text:   req.Content,
	}, nil
}

func toOpenAPIComment(comment *domain.Comment) openapi.Comment {
	return openapi.Comment{
		Id:        &comment.ID,
		ItemId:    &comment.ItemID,
		UserId:    &comment.UserID,
		Content:   &comment.Text,
		CreatedAt: &comment.CreatedAt,
		UpdatedAt: &comment.UpdatedAt,
		DeletedAt: nullable.NewNullNullable[time.Time](),
	}
}

func commentError(err error) error {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, "操作する権限がありません").SetInternal(err)
	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound).SetInternal(err)
	case errors.Is(err, domain.ErrInvalidItemID):
		return echo.NewHTTPError(http.StatusBadRequest, "不正なitemIDです").SetInternal(err)
	default:
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
}
