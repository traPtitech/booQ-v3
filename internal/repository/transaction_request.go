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

type requestRepository struct {
	q *sqlc.Queries
}

func NewRequestRepository(db sqlc.DBTX) domain.RequestRepository {
	return &requestRepository{q: sqlc.New(db)}
}

func (r *requestRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.TransactionRequest, error) {
	row, err := r.q.GetTransactionRequest(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainTransactionRequest(row)
}

func (r *requestRepository) List(ctx context.Context, query domain.TransactionRequestQuery) ([]*domain.TransactionRequest, error) {
	var params sqlc.ListTransactionRequestsParams
	if query.ItemID != nil {
		params.ItemID = sql.NullInt64{Int64: int64(*query.ItemID), Valid: true}
	}
	if query.OwnerKind != nil {
		params.OwnerKind = sqlc.NullTransactionRequestsOwnerKind{
			TransactionRequestsOwnerKind: sqlc.TransactionRequestsOwnerKind(*query.OwnerKind),
			Valid:                        true,
		}
	}
	if query.OwnerID != nil {
		params.OwnerID = sql.NullString{String: *query.OwnerID, Valid: true}
	}
	if query.BorrowerID != nil {
		params.BorrowerID = sql.NullString{String: *query.BorrowerID, Valid: true}
	}
	if query.Status != nil {
		params.Status = sqlc.NullTransactionRequestsStatus{
			TransactionRequestsStatus: sqlc.TransactionRequestsStatus(*query.Status),
			Valid:                     true,
		}
	}

	rows, err := r.q.ListTransactionRequests(ctx, params)
	if err != nil {
		return nil, err
	}

	requests := make([]*domain.TransactionRequest, 0, len(rows))
	for _, row := range rows {
		request, err := toDomainTransactionRequest(row)
		if err != nil {
			return nil, err
		}

		requests = append(requests, request)
	}

	return requests, nil
}

func (r *requestRepository) HasPending(ctx context.Context, key domain.OwnershipKey) (bool, error) {
	return r.q.HasPendingRequest(ctx, sqlc.HasPendingRequestParams{
		ItemID:    int64(key.ItemID),
		OwnerKind: sqlc.TransactionRequestsOwnerKind(key.OwnerKind),
		OwnerID:   key.OwnerID,
	})
}

func (r *requestRepository) Create(ctx context.Context, request *domain.TransactionRequest) (*domain.TransactionRequest, error) {
	if request.Quantity <= 0 || request.Quantity > math.MaxInt32 {
		return nil, domain.ErrInvalidQuantity
	}
	if request.Status != domain.Pending {
		return nil, domain.ErrInvalidState
	}

	key := request.OwnershipKey
	n, err := r.q.CreateTransactionRequest(ctx, sqlc.CreateTransactionRequestParams{
		ID:               request.ID.String(),
		ItemID:           int64(key.ItemID),
		OwnerKind:        sqlc.OwnershipsOwnerKind(key.OwnerKind),
		OwnerID:          key.OwnerID,
		BorrowerID:       request.BorrowerID,
		Quantity:         int32(request.Quantity),
		Purpose:          request.Purpose,
		DueAt:            request.DueAt,
		BorrowInClubRoom: request.BorrowInClubRoom,
		CreatedAt:        request.CreatedAt,
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, domain.ErrNotFound
	}

	return r.GetByID(ctx, request.ID)
}

func (r *requestRepository) Save(ctx context.Context, request *domain.TransactionRequest) error {
	if request.Status == domain.Pending || request.DecidedAt == nil {
		return domain.ErrInvalidState
	}

	n, err := r.q.UpdateTransactionRequest(ctx, sqlc.UpdateTransactionRequestParams{
		ID:           request.ID.String(),
		Status:       sqlc.TransactionRequestsStatus(request.Status),
		DecidedAt:    sql.NullTime{Time: *request.DecidedAt, Valid: true},
		DecidedBy:    sql.NullString{String: request.DecidedBy, Valid: true},
		ReplyMessage: request.ReplyMessage,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrInvalidState
	}

	return nil
}

func toDomainTransactionRequest(row sqlc.TransactionRequest) (*domain.TransactionRequest, error) {
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return nil, err
	}

	request := &domain.TransactionRequest{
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
		Status:           domain.RequestStatus(row.Status),
		CreatedAt:        row.CreatedAt,
		DecidedBy:        row.DecidedBy.String,
		ReplyMessage:     row.ReplyMessage,
	}
	if row.DecidedAt.Valid {
		request.DecidedAt = &row.DecidedAt.Time
	}

	return request, nil
}
