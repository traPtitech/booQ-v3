package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/usecase"
)

type handler struct {
	itemUseCase        usecase.ItemUseCase
	ownershipUseCase   usecase.OwnershipUseCase
	transactionUseCase usecase.TransactionUseCase
}

func NewHandler(
	itemUseCase usecase.ItemUseCase,
	ownershipUseCase usecase.OwnershipUseCase,
	transactionUseCase usecase.TransactionUseCase,
) openapi.ServerInterface {
	return &handler{
		itemUseCase:        itemUseCase,
		ownershipUseCase:   ownershipUseCase,
		transactionUseCase: transactionUseCase,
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
