package domain

//go:generate go tool mockgen -destination=./mock/mock_comment_repository.go -package=mock_domain . CommentRepository
//go:generate go tool mockgen -destination=./mock/mock_file_repository.go -package=mock_domain . FileRepository
//go:generate go tool mockgen -destination=./mock/mock_file_storage.go -package=mock_domain . FileStorage
//go:generate go tool mockgen -destination=./mock/mock_group_repository.go -package=mock_domain . GroupRepository
//go:generate go tool mockgen -destination=./mock/mock_item_repository.go -package=mock_domain . ItemRepository
//go:generate go tool mockgen -destination=./mock/mock_ownership_repository.go -package=mock_domain . OwnershipRepository
//go:generate go tool mockgen -destination=./mock/mock_transaction_repository.go -package=mock_domain . TransactionRepository
//go:generate go tool mockgen -destination=./mock/mock_request_repository.go -package=mock_domain . RequestRepository
//go:generate go tool mockgen -destination=./mock/mock_tx.go -package=mock_domain . TxManager,TxOwnershipRepository
