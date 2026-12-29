package usecase

//go:generate go tool mockgen -destination=./mock/mock_authorizer.go -package=mock_usecase . Authorizer
//go:generate go tool mockgen -destination=./mock/mock_comment_usecase.go -package=mock_usecase . CommentUseCase
//go:generate go tool mockgen -destination=./mock/mock_item_usecase.go -package=mock_usecase . ItemUseCase
//go:generate go tool mockgen -destination=./mock/mock_ownership_usecase.go -package=mock_usecase . OwnershipUseCase
//go:generate go tool mockgen -destination=./mock/mock_transaction_usecase.go -package=mock_usecase . TransactionUseCase
