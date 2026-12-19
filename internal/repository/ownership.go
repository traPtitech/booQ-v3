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
	db *sql.DB
}

func NewOwnershipRepository(db *sql.DB) domain.OwnershipRepository {
	return &ownershipRepository{db: db}
}

func (r *ownershipRepository) Get(ctx context.Context, key domain.OwnershipKey) (*domain.Ownership, error) {
	row, err := sqlc.New(r.db).GetOwnership(ctx, sqlc.GetOwnershipParams{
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
	rows, err := sqlc.New(r.db).ListItemOwnerships(ctx, int64(itemID))
	if err != nil {
		return nil, err
	}

	ownerships := make([]*domain.Ownership, 0, len(rows))
	for _, row := range rows {
		ownerships = append(ownerships, toDomainOwnership(row))
	}

	return ownerships, nil
}

func (r *ownershipRepository) Create(ctx context.Context, ownership *domain.Ownership) (*domain.Ownership, error) {
	if ownership.Quantity < 0 || ownership.Quantity > math.MaxInt32 {
		return nil, domain.ErrInvalidQuantity
	}

	key := ownership.Key
	var created sqlc.Ownership

	err := withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		itemID, err := q.LockItem(ctx, int64(key.ItemID))
		if err != nil {
			return err
		}

		err = q.CreateOwnership(ctx, sqlc.CreateOwnershipParams{
			ItemID:    itemID,
			OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
			OwnerID:   key.OwnerID,
			Quantity:  int32(ownership.Quantity),
			Policy:    sqlc.OwnershipsPolicy(ownership.Policy),
			Memo:      ownership.Memo,
		})
		if errors.Is(err, errDuplicateEntry) {
			return domain.ErrOwnershipAlreadyExists
		}
		if err != nil {
			return err
		}

		created, err = q.GetOwnership(ctx, sqlc.GetOwnershipParams{
			ItemID:    itemID,
			OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
			OwnerID:   key.OwnerID,
		})
		return err
	})
	if err != nil {
		return nil, err
	}

	return toDomainOwnership(created), nil
}

func (r *ownershipRepository) Save(ctx context.Context, ownership *domain.Ownership) error {
	if ownership.Quantity < 0 || ownership.Quantity > math.MaxInt32 {
		return domain.ErrInvalidQuantity
	}

	key := ownership.Key
	return withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		itemID, err := q.LockItem(ctx, int64(key.ItemID))
		if err != nil {
			return err
		}

		params := sqlc.LockOwnershipParams{
			ItemID:    itemID,
			OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
			OwnerID:   key.OwnerID,
		}
		if _, err := q.LockOwnership(ctx, params); err != nil {
			return err
		}

		return q.UpdateOwnership(ctx, sqlc.UpdateOwnershipParams{
			ItemID:    params.ItemID,
			OwnerKind: params.OwnerKind,
			OwnerID:   params.OwnerID,
			Quantity:  int32(ownership.Quantity),
			Policy:    sqlc.OwnershipsPolicy(ownership.Policy),
			Memo:      ownership.Memo,
		})
	})
}

func (r *ownershipRepository) Delete(ctx context.Context, key domain.OwnershipKey) error {
	return withTx(ctx, r.db, nil, func(q *sqlc.Queries) error {
		itemID, err := q.LockItem(ctx, int64(key.ItemID))
		if err != nil {
			return err
		}

		params := sqlc.LockOwnershipParams{
			ItemID:    itemID,
			OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
			OwnerID:   key.OwnerID,
		}
		if _, err := q.LockOwnership(ctx, params); err != nil {
			return err
		}

		inUse, err := q.IsOwnershipInUse(ctx, sqlc.IsOwnershipInUseParams(params))
		if err != nil {
			return err
		}
		if inUse.Bool {
			return domain.ErrOwnershipInUse
		}

		return q.DeleteOwnership(ctx, sqlc.DeleteOwnershipParams(params))
	})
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
