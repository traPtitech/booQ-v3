package usecase

import (
	"time"

	"github.com/traPtitech/booQ-v3/.tmp/individual/domain"
)

type LendingUseCase struct {
	Ownerships   domain.OwnershipRepository
	Requests     domain.RequestRepository
	Transactions domain.TransactionRepository
}

// now はフローを説明するために引数で渡す。Clock や実行環境は作らない。
// 同じ個体の状態確認から保存までは一つの業務操作。排他制御の実装は省略。
func (u LendingUseCase) Borrow(
	ownershipID int,
	borrowerID string,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*domain.Transaction, error) {
	o, err := u.Ownerships.GetByID(ownershipID)
	if err != nil {
		return nil, err
	}

	borrowed, err := u.Transactions.HasBorrowed(o.ID)
	if err != nil {
		return nil, err
	}

	if err := o.CanBorrowImmediately(borrowed); err != nil {
		return nil, err
	}

	loan, err := domain.NewTransaction(
		*o,
		borrowerID,
		purpose,
		dueAt,
		borrowInClubRoom,
		nil,
		now,
	)
	if err != nil {
		return nil, err
	}

	return u.Transactions.Create(loan)
}

func (u LendingUseCase) RequestBorrow(
	ownershipID int,
	borrowerID string,
	purpose string,
	dueAt time.Time,
	borrowInClubRoom bool,
	now time.Time,
) (*domain.TransactionRequest, error) {
	o, err := u.Ownerships.GetByID(ownershipID)
	if err != nil {
		return nil, err
	}

	if err := o.CanRequest(); err != nil {
		return nil, err
	}

	request, err := domain.NewRequest(
		*o,
		borrowerID,
		purpose,
		dueAt,
		borrowInClubRoom,
		now,
	)
	if err != nil {
		return nil, err
	}

	return u.Requests.Create(request)
}

func (u LendingUseCase) ApproveRequest(actor string, id int, message string, now time.Time) (*domain.Transaction, error) {
	request, err := u.Requests.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != domain.Pending {
		return nil, domain.ErrInvalidState
	}

	o, err := u.Ownerships.GetByID(request.OwnershipID)
	if err != nil {
		return nil, err
	}

	borrowed, err := u.Transactions.HasBorrowed(o.ID)
	if err != nil {
		return nil, err
	}

	if err := o.CanApprove(borrowed); err != nil {
		return nil, err
	}

	next := *request
	loan, err := next.Approve(*o, actor, message, now)
	if err != nil {
		return nil, err
	}

	// 認可は全許可。申請承認と貸出作成を一体として扱うことだけ示す。
	return u.Requests.SaveApproval(&next, loan)
}

func (u LendingUseCase) RejectRequest(actor string, id int, message string, now time.Time) error {
	request, err := u.Requests.GetByID(id)
	if err != nil {
		return err
	}

	next := *request
	if err := next.Reject(actor, message, now); err != nil {
		return err
	}

	return u.Requests.Save(&next)
}

func (u LendingUseCase) CancelRequest(actor string, id int, now time.Time) error {
	request, err := u.Requests.GetByID(id)
	if err != nil {
		return err
	}

	next := *request
	if err := next.Cancel(actor, now); err != nil {
		return err
	}

	return u.Requests.Save(&next)
}

func (u LendingUseCase) Return(id int, message string, now time.Time) error {
	loan, err := u.Transactions.GetByID(id)
	if err != nil {
		return err
	}

	next := *loan

	// 現在の Policy と借り手本人かどうかは検査せず、全量返却する。
	if err := next.Return(message, now); err != nil {
		return err
	}

	return u.Transactions.Save(&next)
}

func (u LendingUseCase) GetRequest(id int) (*domain.TransactionRequest, error) {
	return u.Requests.GetByID(id)
}

func (u LendingUseCase) GetTransaction(id int) (*domain.Transaction, error) {
	return u.Transactions.GetByID(id)
}
