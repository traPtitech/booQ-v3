package usecase

import "errors"

var (
	ErrAlreadyLiked       = errors.New("already liked")
	ErrNotLiked           = errors.New("not liked")
	ErrInvalidSearchQuery = errors.New("offset requires limit")

	ErrConceptOnly = errors.New("concept only: processing omitted")
)
