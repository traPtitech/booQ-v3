package domain

import "context"

type TxManager interface {
	// WithinTx はfnが成功したらコミットし、エラーを返したらロールバックする
	WithinTx(ctx context.Context, fn func(TxRepositories) error) error
}

type TxRepositories struct {
	Ownership   TxOwnershipRepository
	Transaction TransactionRepository
	Request     RequestRepository
}

type TxOwnershipRepository interface {
	OwnershipRepository
	// GetForUpdate はOwnershipRepositoryのGetに加えて，ownershipsをロックする
	GetForUpdate(ctx context.Context, key OwnershipKey) (*Ownership, error)
}
