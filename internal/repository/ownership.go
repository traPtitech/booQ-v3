package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type ownershipRepository struct {
	q *sqlc.Queries
}

func NewOwnershipRepository(db *sql.DB) domain.OwnershipRepository {
	return &ownershipRepository{q: sqlc.New(db)}
}

func NewOwnershipTxManager(db *sql.DB) domain.TxManager[domain.OwnershipRepositories] {
	return &txManager[domain.OwnershipRepositories]{
		db: db,
		repositories: func(q *sqlc.Queries) domain.OwnershipRepositories {
			return domain.OwnershipRepositories{
				Item:        &itemRepository{q: q},
				Ownership:   &ownershipRepository{q: q},
				Transaction: &transactionRepository{q: q},
				Request:     &requestRepository{q: q},
			}
		},
	}
}

func (r *ownershipRepository) Get(ctx context.Context, key domain.OwnershipKey) (*domain.Ownership, error) {
	row, err := r.q.GetOwnership(ctx, sqlc.GetOwnershipParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainOwnership(row), nil
}

func (r *ownershipRepository) ListByItemID(ctx context.Context, itemID int) ([]*domain.Ownership, error) {
	rows, err := r.q.ListItemOwnerships(ctx, int64(itemID))
	if err != nil {
		return nil, err
	}

	ownerships := make([]*domain.Ownership, 0, len(rows))
	for _, row := range rows {
		ownerships = append(ownerships, toDomainOwnership(row))
	}

	return ownerships, nil
}

func (r *ownershipRepository) GetForUpdate(ctx context.Context, key domain.OwnershipKey) (*domain.Ownership, error) {
	if _, err := r.q.LockItemForShare(ctx, int64(key.ItemID)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	row, err := r.q.LockOwnership(ctx, sqlc.LockOwnershipParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainOwnership(row), nil
}

func (r *ownershipRepository) Create(ctx context.Context, ownership *domain.Ownership) (*domain.Ownership, error) {
	if ownership.Quantity < 0 || ownership.Quantity > math.MaxInt32 {
		return nil, domain.ErrInvalidQuantity
	}

	key := ownership.Key
	itemID, err := r.q.LockItemForShare(ctx, int64(key.ItemID))
	if err != nil {
		return nil, err
	}

	err = r.q.CreateOwnership(ctx, sqlc.CreateOwnershipParams{
		ItemID:    itemID,
		OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
		Quantity:  int32(ownership.Quantity),
		Policy:    sqlc.OwnershipsPolicy(ownership.Policy),
		Memo:      ownership.Memo,
	})
	if errors.Is(err, errDuplicateEntry) {
		return nil, domain.ErrOwnershipAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	return r.Get(ctx, key)
}

func (r *ownershipRepository) Save(ctx context.Context, ownership *domain.Ownership) error {
	if ownership.Quantity < 0 || ownership.Quantity > math.MaxInt32 {
		return domain.ErrInvalidQuantity
	}

	key := ownership.Key
	return r.q.UpdateOwnership(ctx, sqlc.UpdateOwnershipParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
		Quantity:  int32(ownership.Quantity),
		Policy:    sqlc.OwnershipsPolicy(ownership.Policy),
		Memo:      ownership.Memo,
	})
}

func (r *ownershipRepository) Delete(ctx context.Context, key domain.OwnershipKey) error {
	params := sqlc.DeleteOwnershipParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
	}
	inUse, err := r.q.IsOwnershipInUse(ctx, sqlc.IsOwnershipInUseParams(params))
	if err != nil {
		return err
	}
	if inUse.Bool {
		return domain.ErrOwnershipInUse
	}

	return r.q.DeleteOwnership(ctx, params)
}

func toDomainOwnership(row sqlc.Ownership) *domain.Ownership {
	return &domain.Ownership{
		Key: domain.OwnershipKey{
			ItemID:    int(row.ItemID),
			OwnerKind: domain.OwnerKind(row.OwnerKind),
			OwnerID:   row.OwnerID,
		},
		Quantity: int(row.Quantity),
		Policy:   domain.LendingPolicy(row.Policy),
		Memo:     row.Memo,
	}
}
