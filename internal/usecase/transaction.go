package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

type LendingRepositories struct {
	Ownership   domain.TxOwnershipRepository
	Transaction domain.TransactionRepository
	Request     domain.RequestRepository
}

type TransactionUseCase interface {
	// Borrow は申請なしで貸し出す
	Borrow(
		ctx context.Context,
		key domain.OwnershipKey,
		quantity int,
		purpose string,
		dueAt time.Time,
		borrowInClubRoom bool,
	) (*domain.Transaction, error)

	// RequestBorrow は貸出申請が必要な場合に，新しく申請を作成する
	RequestBorrow(
		ctx context.Context,
		key domain.OwnershipKey,
		quantity int,
		purpose string,
		dueAt time.Time,
		borrowInClubRoom bool,
	) (*domain.TransactionRequest, error)

	// 申請なし
	Return(ctx context.Context, id uuid.UUID, message string) (*domain.Transaction, error)

	// 申請あり
	ApproveRequest(ctx context.Context, id uuid.UUID, message string) (*domain.Transaction, error)
	RejectRequest(ctx context.Context, id uuid.UUID, message string) (*domain.TransactionRequest, error)
	CancelRequest(ctx context.Context, id uuid.UUID) error

	ListTransactions(ctx context.Context, itemID *int) ([]*domain.Transaction, error)
	ListBorrowRequests(ctx context.Context, query domain.TransactionRequestQuery) ([]*domain.TransactionRequest, error)
}

type transactionUseCase struct {
	txManager       domain.TxManager[LendingRepositories]
	requestRepo     domain.RequestRepository
	transactionRepo domain.TransactionRepository
	authorizer      Authorizer
}

func NewTransactionUseCase(
	txManager domain.TxManager[LendingRepositories],
	requestRepo domain.RequestRepository,
	transactionRepo domain.TransactionRepository,
	authorizer Authorizer,
) TransactionUseCase {
	return &transactionUseCase{
		txManager:       txManager,
		requestRepo:     requestRepo,
		transactionRepo: transactionRepo,
		authorizer:      authorizer,
	}
}

func (u *transactionUseCase) Borrow(
	ctx context.Context,
	key domain.OwnershipKey,
	quantity int,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
) (*domain.Transaction, error) {
	borrowerID, ok := auth.GetUserID(ctx)
	if !ok || borrowerID == "" {
		return nil, domain.ErrForbidden
	}

	var created *domain.Transaction

	err := u.txManager.WithinTx(ctx, func(repos LendingRepositories) error {
		ownership, err := repos.Ownership.GetForUpdate(ctx, key)
		if err != nil {
			return err
		}

		if err := ownership.RequirePolicy(domain.Immediate); err != nil {
			return err
		}

		borrowed, err := repos.Transaction.SumBorrowedQuantity(ctx, key)
		if err != nil {
			return err
		}

		if err := ownership.CheckQuantity(quantity, borrowed); err != nil {
			return err
		}

		transaction, err := domain.NewTransaction(
			key,
			borrowerID,
			quantity,
			purpose,
			dueAt,
			borrowInClubRoom,
			time.Now(),
		)
		if err != nil {
			return err
		}

		created, err = repos.Transaction.Create(ctx, &transaction)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (u *transactionUseCase) RequestBorrow(
	ctx context.Context,
	key domain.OwnershipKey,
	quantity int,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
) (*domain.TransactionRequest, error) {
	borrowerID, ok := auth.GetUserID(ctx)
	if !ok || borrowerID == "" {
		return nil, domain.ErrForbidden
	}

	var created *domain.TransactionRequest

	err := u.txManager.WithinTx(ctx, func(repos LendingRepositories) error {
		ownership, err := repos.Ownership.GetForUpdate(ctx, key)
		if err != nil {
			return err
		}

		if err := ownership.RequirePolicy(domain.ApprovalRequired); err != nil {
			return err
		}

		// 申請時には在庫を確保しないため、総数と比較して借りられるかチェック
		if err := ownership.CheckQuantity(quantity, 0); err != nil {
			return err
		}

		request, err := domain.NewTransactionRequest(
			key,
			borrowerID,
			quantity,
			purpose,
			dueAt,
			borrowInClubRoom,
			time.Now(),
		)
		if err != nil {
			return err
		}

		created, err = repos.Request.Create(ctx, &request)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (u *transactionUseCase) ApproveRequest(ctx context.Context, id uuid.UUID, message string) (*domain.Transaction, error) {
	actor, ok := auth.GetUserID(ctx)
	if !ok || actor == "" {
		return nil, domain.ErrForbidden
	}

	request, err := u.requestRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := u.authorizer.RequireOwner(ctx, request.OwnershipKey.Owner()); err != nil {
		return nil, err
	}

	if request.Status != domain.Pending {
		return nil, domain.ErrInvalidState
	}

	var created *domain.Transaction

	err = u.txManager.WithinTx(ctx, func(repos LendingRepositories) error {
		ownership, err := repos.Ownership.GetForUpdate(ctx, request.OwnershipKey)
		if err != nil {
			return err
		}

		if err := ownership.RequirePolicy(domain.ApprovalRequired); err != nil {
			return err
		}

		borrowed, err := repos.Transaction.SumBorrowedQuantity(ctx, request.OwnershipKey)
		if err != nil {
			return err
		}

		if err := ownership.CheckQuantity(request.Quantity, borrowed); err != nil {
			return err
		}

		approved, transaction, err := request.Approve(actor, message, time.Now())
		if err != nil {
			return err
		}

		if err := repos.Request.Save(ctx, &approved); err != nil {
			return err
		}

		created, err = repos.Transaction.Create(ctx, &transaction)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (u *transactionUseCase) RejectRequest(ctx context.Context, id uuid.UUID, message string) (*domain.TransactionRequest, error) {
	actor, ok := auth.GetUserID(ctx)
	if !ok || actor == "" {
		return nil, domain.ErrForbidden
	}

	request, err := u.requestRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := u.authorizer.RequireOwner(ctx, request.OwnershipKey.Owner()); err != nil {
		return nil, err
	}

	rejected, err := request.Reject(actor, message, time.Now())
	if err != nil {
		return nil, err
	}

	if err := u.requestRepo.Save(ctx, &rejected); err != nil {
		return nil, err
	}

	return &rejected, nil
}

func (u *transactionUseCase) CancelRequest(ctx context.Context, id uuid.UUID) error {
	actor, ok := auth.GetUserID(ctx)
	if !ok || actor == "" {
		return domain.ErrForbidden
	}

	request, err := u.requestRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if actor != request.BorrowerID {
		return domain.ErrForbidden
	}

	cancelled, err := request.Cancel(actor, time.Now())
	if err != nil {
		return err
	}

	return u.requestRepo.Save(ctx, &cancelled)
}

func (u *transactionUseCase) Return(ctx context.Context, id uuid.UUID, message string) (*domain.Transaction, error) {
	actor, ok := auth.GetUserID(ctx)
	if !ok || actor == "" {
		return nil, domain.ErrForbidden
	}

	transaction, err := u.transactionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if actor != transaction.BorrowerID {
		return nil, domain.ErrForbidden
	}

	returned, err := transaction.Return(message, time.Now())
	if err != nil {
		return nil, err
	}

	if err := u.transactionRepo.Save(ctx, &returned); err != nil {
		return nil, err
	}

	return &returned, nil
}

func (u *transactionUseCase) ListTransactions(ctx context.Context, itemID *int) ([]*domain.Transaction, error) {
	if itemID != nil && *itemID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	return u.transactionRepo.List(ctx, itemID)
}

func (u *transactionUseCase) ListBorrowRequests(
	ctx context.Context,
	query domain.TransactionRequestQuery,
) ([]*domain.TransactionRequest, error) {
	if query.ItemID != nil && *query.ItemID <= 0 {
		return nil, domain.ErrInvalidItemID
	}

	return u.requestRepo.List(ctx, query)
}
