package repository

import (
	"context"
	"database/sql"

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
			Ownership:   &txOwnershipRepository{ownershipReader{q: q}},
			Transaction: &transactionRepository{q: q},
			Request:     &requestRepository{q: q},
		})
	})
}
