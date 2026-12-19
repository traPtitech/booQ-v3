package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type txManager struct {
	db *sql.DB
}

func NewTxManager(db *sql.DB) domain.TxManager {
	return &txManager{db: db}
}

func (m *txManager) WithinTx(ctx context.Context, fn func(domain.TxRepositories) error) error {
	opts := &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	}

	return withTx(ctx, m.db, opts, func(q *sqlc.Queries) error {
		return fn(domain.TxRepositories{
			Item:        &itemRepository{q: q},
			Ownership:   &ownershipRepository{q: q},
			Transaction: &transactionRepository{q: q},
			Request:     &requestRepository{q: q},
		})
	})
}

func (m *txManager) WithinReadOnlyTx(ctx context.Context, fn func(domain.ReadOnlyRepositories) error) error {
	opts := &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	}

	return withTx(ctx, m.db, opts, func(q *sqlc.Queries) error {
		return fn(domain.ReadOnlyRepositories{
			Item:      &itemRepository{q: q},
			Ownership: &ownershipRepository{q: q},
		})
	})
}

func withTx(
	ctx context.Context,
	db *sql.DB,
	opts *sql.TxOptions,
	fn func(*sqlc.Queries) error,
) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	err = fn(sqlc.New(tx))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}
