package domain

import "context"

type TxManager[T any] interface {
	// WithinTx はfnが成功したらコミットし、エラーを返したらロールバックする
	WithinTx(ctx context.Context, fn func(T) error) error

	// WithinReadOnlyTx は複数の読み取りで同じスナップショットを使用する
	WithinReadOnlyTx(ctx context.Context, fn func(T) error) error
}
