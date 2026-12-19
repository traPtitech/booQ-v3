package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/repository/sqlc"
)

type transactionRepository struct {
	q *sqlc.Queries
}

func NewTransactionRepository(db *sql.DB) domain.TransactionRepository {
	return &transactionRepository{q: sqlc.New(db)}
}

func NewLendingTxManager(db *sql.DB) domain.TxManager[domain.LendingRepositories] {
	return &txManager[domain.LendingRepositories]{
		db: db,
		repositories: func(q *sqlc.Queries) domain.LendingRepositories {
			return domain.LendingRepositories{
				Ownership:   &ownershipRepository{q: q},
				Transaction: &transactionRepository{q: q},
				Request:     &requestRepository{q: q},
			}
		},
	}
}

func (r *transactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	row, err := r.q.GetTransaction(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainTransaction(row)
}

func (r *transactionRepository) List(ctx context.Context, itemID *int) ([]*domain.Transaction, error) {
	var params sqlc.ListTransactionsParams
	if itemID != nil {
		params.ItemID = sql.NullInt64{Int64: int64(*itemID), Valid: true}
	}

	rows, err := r.q.ListTransactions(ctx, params)
	if err != nil {
		return nil, err
	}

	loans := make([]*domain.Transaction, 0, len(rows))
	for _, row := range rows {
		loan, err := toDomainTransaction(row)
		if err != nil {
			return nil, err
		}

		loans = append(loans, loan)
	}

	return loans, nil
}

func (r *transactionRepository) SumBorrowedQuantity(ctx context.Context, key domain.OwnershipKey) (int, error) {
	borrowed, err := r.q.SumBorrowedQuantity(ctx, sqlc.SumBorrowedQuantityParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.TransactionsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
	})
	if err != nil {
		return 0, err
	}

	return int(borrowed), nil
}

func (r *transactionRepository) Create(ctx context.Context, loan *domain.Transaction) (*domain.Transaction, error) {
	if loan.Quantity <= 0 || loan.Quantity > math.MaxInt32 {
		return nil, domain.ErrInvalidQuantity
	}
	if loan.Status != domain.Borrowed {
		return nil, domain.ErrInvalidState
	}

	var requestID sql.NullString
	if loan.RequestID != nil {
		requestID = sql.NullString{String: loan.RequestID.String(), Valid: true}
	}

	key := loan.OwnershipKey
	n, err := r.q.CreateTransaction(ctx, sqlc.CreateTransactionParams{
		ID:               loan.ID.String(),
		ItemID:           int64(key.ItemID),
		OwnerKind:        sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:          key.OwnerID,
		BorrowerID:       loan.BorrowerID,
		Quantity:         int32(loan.Quantity),
		Purpose:          loan.Purpose,
		DueAt:            loan.DueAt,
		BorrowInClubRoom: loan.BorrowInClubRoom,
		RequestID:        requestID,
		CheckedOutAt:     loan.CheckedOutAt,
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, domain.ErrNotFound
	}

	return r.GetByID(ctx, loan.ID)
}

func (r *transactionRepository) Save(ctx context.Context, loan *domain.Transaction) error {
	if loan.Status != domain.Returned || loan.ReturnedAt == nil {
		return domain.ErrInvalidState
	}

	n, err := r.q.UpdateTransactionAsReturned(ctx, sqlc.UpdateTransactionAsReturnedParams{
		ID:            loan.ID.String(),
		ReturnedAt:    sql.NullTime{Time: *loan.ReturnedAt, Valid: true},
		ReturnMessage: loan.ReturnMessage,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrInvalidState
	}

	return nil
}

func toDomainTransaction(row sqlc.Transaction) (*domain.Transaction, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, err
	}

	loan := &domain.Transaction{
		ID: id,
		OwnershipKey: domain.OwnershipKey{
			ItemID:    int(row.ItemID),
			OwnerKind: domain.OwnerKind(row.OwnerKind),
			OwnerID:   row.OwnerID,
		},
		BorrowerID:       row.BorrowerID,
		Quantity:         int(row.Quantity),
		Purpose:          row.Purpose,
		DueAt:            row.DueAt,
		BorrowInClubRoom: row.BorrowInClubRoom,
		Status:           domain.TransactionStatus(row.Status),
		CheckedOutAt:     row.CheckedOutAt,
		ReturnMessage:    row.ReturnMessage,
	}
	if row.RequestID.Valid {
		requestID, err := uuid.Parse(row.RequestID.String)
		if err != nil {
			return nil, err
		}
		loan.RequestID = &requestID
	}
	if row.ReturnedAt.Valid {
		loan.ReturnedAt = &row.ReturnedAt.Time
	}

	return loan, nil
}
