package domain

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidItemID  = errors.New("invalid item ID")
	ErrOwnershipInUse = errors.New("ownership has active loans or requests")
)
