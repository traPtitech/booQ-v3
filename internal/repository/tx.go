package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type txManager[T any] struct {
	db           *sql.DB
	repositories func(*sqlc.Queries) T
}

func (m *txManager[T]) WithinTx(ctx context.Context, fn func(T) error) error {
	opts := &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	}

	return m.withTx(ctx, opts, fn)
}

func (m *txManager[T]) WithinReadOnlyTx(ctx context.Context, fn func(T) error) error {
	opts := &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	}

	return m.withTx(ctx, opts, fn)
}

func (m *txManager[T]) withTx(
	ctx context.Context,
	opts *sql.TxOptions,
	fn func(T) error,
) error {
	tx, err := m.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	err = fn(m.repositories(sqlc.New(tx)))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}
