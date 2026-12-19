package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/middleware"
)

func (h handler) GetTransactions(ctx echo.Context, params openapi.GetTransactionsParams) error {
	loans, err := h.transactionUseCase.ListTransactions(ctx.Request().Context(), params.ItemId)
	if err != nil {
		return transactionError(err)
	}

	result := make([]openapi.Transaction, 0, len(loans))
	for _, loan := range loans {
		result = append(result, toOpenAPITransaction(loan))
	}

	return ctx.JSON(http.StatusOK, result)
}

func (h handler) GetBorrowRequests(ctx echo.Context, params openapi.GetBorrowRequestsParams) error {
	query := domain.TransactionRequestQuery{
		ItemID:     params.ItemId,
		OwnerID:    params.OwnerId,
		BorrowerID: params.BorrowerId,
	}
	if params.OwnerKind != nil {
		kind, err := domain.ParseOwnerKind(*params.OwnerKind)
		if err != nil {
			return transactionError(err)
		}
		query.OwnerKind = &kind
	}
	if params.Status != nil {
		status, err := domain.ParseRequestStatus(*params.Status)
		if err != nil {
			return transactionError(err)
		}
		query.Status = &status
	}

	requests, err := h.transactionUseCase.ListBorrowRequests(ctx.Request().Context(), query)
	if err != nil {
		return transactionError(err)
	}

	result := make([]openapi.TransactionRequest, 0, len(requests))
	for _, request := range requests {
		result = append(result, toOpenAPITransactionRequest(request))
	}

	return ctx.JSON(http.StatusOK, result)
}

func (h handler) PostBorrow(ctx echo.Context) error {
	var req openapi.PostBorrowJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	c := ctx.Request().Context()
	borrowerID, ok := middleware.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	if req.BorrowerId != nil && *req.BorrowerId != borrowerID {
		return echo.NewHTTPError(http.StatusBadRequest, "borrowerIdがログインユーザーと一致しません")
	}

	if req.ItemId == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "itemIdが必要です")
	}
	if req.OwnerKind == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ownerKindが必要です")
	}
	if req.OwnerId == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ownerIdが必要です")
	}
	if req.Quantity == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "quantityが必要です")
	}
	if req.DueAt == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "dueAtが必要です")
	}

	key, err := toDomainOwnershipKey(*req.ItemId, string(*req.OwnerKind), *req.OwnerId)
	if err != nil {
		return err
	}

	purpose := ""
	if req.Purpose != nil {
		purpose = *req.Purpose
	}
	borrowInClubRoom := req.BorrowInClubRoom != nil && *req.BorrowInClubRoom

	created, err := h.transactionUseCase.Borrow(
		c,
		key,
		borrowerID,
		*req.Quantity,
		purpose,
		*req.DueAt,
		borrowInClubRoom,
	)
	if errors.Is(err, domain.ErrInvalidPolicy) {
		return echo.NewHTTPError(http.StatusConflict, "この物品は貸出申請が必要です").SetInternal(err)
	}
	if err != nil {
		return transactionError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPITransaction(created))
}

func (h handler) PostBorrowRequest(ctx echo.Context) error {
	var req openapi.PostBorrowRequestJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	c := ctx.Request().Context()
	borrowerID, ok := middleware.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	if req.BorrowerId != nil && *req.BorrowerId != borrowerID {
		return echo.NewHTTPError(http.StatusForbidden)
	}

	if req.ItemId == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "itemIdが必要です")
	}
	if req.OwnerKind == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ownerKindが必要です")
	}
	if req.OwnerId == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ownerIdが必要です")
	}
	if req.Quantity == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "quantityが必要です")
	}
	if req.DueAt == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "dueAtが必要です")
	}

	key, err := toDomainOwnershipKey(*req.ItemId, string(*req.OwnerKind), *req.OwnerId)
	if err != nil {
		return err
	}

	purpose := ""
	if req.Purpose != nil {
		purpose = *req.Purpose
	}
	borrowInClubRoom := req.BorrowInClubRoom != nil && *req.BorrowInClubRoom

	created, err := h.transactionUseCase.RequestBorrow(
		c,
		key,
		borrowerID,
		*req.Quantity,
		purpose,
		*req.DueAt,
		borrowInClubRoom,
	)
	if errors.Is(err, domain.ErrInvalidPolicy) {
		return echo.NewHTTPError(http.StatusConflict, "この物品は貸出申請が不要です").SetInternal(err)
	}
	if err != nil {
		return transactionError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPITransactionRequest(created))
}

func (h handler) PostBorrowRequestApprove(ctx echo.Context, requestID uuid.UUID) error {
	var req openapi.PostBorrowRequestApproveJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	message := ""
	if req.ReplyMessage != nil {
		message = *req.ReplyMessage
	}

	c := ctx.Request().Context()
	actor, ok := middleware.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	updated, err := h.transactionUseCase.ApproveRequest(c, actor, requestID, message)
	if err != nil {
		return transactionError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPITransaction(updated))
}

func (h handler) PostBorrowRequestReject(ctx echo.Context, requestID uuid.UUID) error {
	var req openapi.PostBorrowRequestRejectJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	message := ""
	if req.ReplyMessage != nil {
		message = *req.ReplyMessage
	}

	c := ctx.Request().Context()
	actor, ok := middleware.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	updated, err := h.transactionUseCase.RejectRequest(c, actor, requestID, message)
	if err != nil {
		return transactionError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPITransactionRequest(updated))
}

func (h handler) PostBorrowRequestCancel(ctx echo.Context, requestID uuid.UUID) error {
	c := ctx.Request().Context()
	actor, ok := middleware.GetUserID(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized)
	}

	err := h.transactionUseCase.CancelRequest(c, actor, requestID)
	if err != nil {
		return transactionError(err)
	}

	return ctx.NoContent(http.StatusOK)
}

func (h handler) PostReturn(ctx echo.Context, transactionID uuid.UUID) error {
	var req openapi.PostReturnJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "リクエストボディが不正です")
	}

	message := ""
	if req.ReturnMessage != nil {
		message = *req.ReturnMessage
	}

	c := ctx.Request().Context()
	updated, err := h.transactionUseCase.Return(c, transactionID, message)
	if err != nil {
		return transactionError(err)
	}

	return ctx.JSON(http.StatusOK, toOpenAPITransaction(updated))
}

func transactionError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound).SetInternal(err)
	case errors.Is(err, domain.ErrInvalidItemID):
		return echo.NewHTTPError(http.StatusBadRequest, "不正なitemIDです").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidOwnerKind):
		return echo.NewHTTPError(http.StatusBadRequest, "不正なownerKindです").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidRequestStatus):
		return echo.NewHTTPError(http.StatusBadRequest, "不正な申請ステータスです").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidQuantity):
		return echo.NewHTTPError(http.StatusBadRequest, "正しい数量を設定してください").SetInternal(err)
	case errors.Is(err, domain.ErrInsufficientQuantity):
		return echo.NewHTTPError(http.StatusBadRequest, "貸出可能な数量を超えています").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidDueDate):
		return echo.NewHTTPError(http.StatusBadRequest, "返却期限は未来の日時を指定してください").SetInternal(err)
	case errors.Is(err, domain.ErrLendingDisabled):
		return echo.NewHTTPError(http.StatusBadRequest, "この物品は貸出できません").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidPolicy):
		return echo.NewHTTPError(http.StatusBadRequest, "この物品は貸出申請を承認できません").SetInternal(err)
	case errors.Is(err, domain.ErrInvalidState):
		return echo.NewHTTPError(http.StatusBadRequest, "現在の状態ではこの操作はできません").SetInternal(err)
	default:
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
}

func toOpenAPITransaction(value *domain.Transaction) openapi.Transaction {
	kind := openapi.TransactionOwnerKind(value.OwnershipKey.OwnerKind)
	status := openapi.TransactionStatus(value.Status)

	return openapi.Transaction{
		Id:               &value.ID,
		ItemId:           &value.OwnershipKey.ItemID,
		OwnerKind:        &kind,
		OwnerId:          &value.OwnershipKey.OwnerID,
		BorrowerId:       &value.BorrowerID,
		Quantity:         &value.Quantity,
		Purpose:          &value.Purpose,
		DueAt:            &value.DueAt,
		BorrowInClubRoom: &value.BorrowInClubRoom,
		Status:           &status,
		CheckedOutAt:     &value.CheckedOutAt,
		ReturnedAt:       value.ReturnedAt,
		ReturnMessage:    &value.ReturnMessage,
	}
}

func toOpenAPITransactionRequest(value *domain.TransactionRequest) openapi.TransactionRequest {
	kind := openapi.TransactionRequestOwnerKind(value.OwnershipKey.OwnerKind)
	status := openapi.TransactionRequestStatus(value.Status)

	return openapi.TransactionRequest{
		Id:               &value.ID,
		ItemId:           &value.OwnershipKey.ItemID,
		OwnerKind:        &kind,
		OwnerId:          &value.OwnershipKey.OwnerID,
		BorrowerId:       &value.BorrowerID,
		Quantity:         &value.Quantity,
		Purpose:          &value.Purpose,
		DueAt:            &value.DueAt,
		BorrowInClubRoom: &value.BorrowInClubRoom,
		Status:           &status,
		ReplyMessage:     &value.ReplyMessage,
	}
}
