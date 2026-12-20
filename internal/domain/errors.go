package domain

import "errors"

var (
	ErrNotFound                 = errors.New("not found")
	ErrForbidden                = errors.New("forbidden")
	ErrGroupAlreadyExists       = errors.New("group already exists")
	ErrGroupAdminAlreadyExists  = errors.New("group admin already exists")
	ErrInvalidItemID            = errors.New("invalid item ID")
	ErrOwnerChangeNotAllowed    = errors.New("ownership transfer is not supported")
	ErrOwnershipAlreadyExists   = errors.New("ownership already exists")
	ErrOwnershipInUse           = errors.New("ownership has active loans or requests")
	ErrInvalidQuantity          = errors.New("invalid quantity")
	ErrLendingDisabled          = errors.New("lending disabled")
	ErrInvalidOwnerKind         = errors.New("invalid owner kind")
	ErrInvalidPolicy            = errors.New("invalid policy")
	ErrInsufficientQuantity     = errors.New("insufficient quantity")
	ErrInvalidTransactionStatus = errors.New("invalid transaction status")
	ErrInvalidRequestStatus     = errors.New("invalid request status")
	ErrInvalidState             = errors.New("invalid state")
	ErrInvalidDueDate           = errors.New("due date must be in the future")
	ErrFileTooLarge             = errors.New("file is too large")
	ErrInvalidFileType          = errors.New("invalid file type")
)
