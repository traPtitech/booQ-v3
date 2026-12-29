package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/nullable"
	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
)

func (h handler) PostComment(ctx echo.Context, itemID int) error {
	var req openapi.PostCommentJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	c := ctx.Request().Context()
	userID, ok := auth.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	comment, err := toDomainComment(itemID, userID, req)
	if err != nil {
		return err
	}

	created, err := h.commentUseCase.CreateComment(c, comment)
	if err != nil {
		return commentError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPIComment(created))
}

func toDomainComment(itemID int, userID string, req openapi.PostCommentJSONRequestBody) (domain.Comment, error) {
	if itemID <= 0 {
		return domain.Comment{}, echo.NewHTTPError(http.StatusBadRequest, "不正なitemIDです")
	}
	if req.ItemId != nil && *req.ItemId != itemID {
		return domain.Comment{}, echo.NewHTTPError(http.StatusBadRequest, "itemIdが違います")
	}
	if req.UserId != nil && *req.UserId != userID {
		return domain.Comment{}, echo.NewHTTPError(http.StatusBadRequest, "userIdがログインユーザーと一致しません")
	}
	if req.Content == nil {
		return domain.Comment{}, echo.NewHTTPError(http.StatusBadRequest, "contentは必須です")
	}

	return domain.Comment{
		ItemID: itemID,
		UserID: userID,
		Text:   *req.Content,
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
