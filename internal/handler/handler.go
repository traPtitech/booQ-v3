package handler

import (
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/usecase"
)

type handler struct {
	itemUseCase      usecase.ItemUseCase
	ownershipUseCase usecase.OwnershipUseCase
}

func NewHandler(itemUseCase usecase.ItemUseCase, ownershipUseCase usecase.OwnershipUseCase) openapi.ServerInterface {
	return &handler{
		itemUseCase:      itemUseCase,
		ownershipUseCase: ownershipUseCase,
	}
}

func (h handler) PostFile(ctx echo.Context) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) GetFile(ctx echo.Context, fileId string) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) GetItems(ctx echo.Context, params openapi.GetItemsParams) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostComment(ctx echo.Context, itemId int) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) DeleteLike(ctx echo.Context, itemId int) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostLike(ctx echo.Context, itemId int) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) GetBorrowRequests(ctx echo.Context, params openapi.GetBorrowRequestsParams) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostBorrowRequest(ctx echo.Context) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostBorrowRequestApprove(ctx echo.Context, requestId openapi_types.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostBorrowRequestCancel(ctx echo.Context, requestId openapi_types.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostBorrowRequestReject(ctx echo.Context, requestId openapi_types.UUID) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) GetTransactions(ctx echo.Context, params openapi.GetTransactionsParams) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostBorrow(ctx echo.Context) error {
	//TODO implement me
	panic("implement me")
}

func (h handler) PostReturn(ctx echo.Context, transactionId openapi_types.UUID) error {
	//TODO implement me
	panic("implement me")
}
