package domain

import "fmt"

type OwnerKind string

const (
	OwnerUser  OwnerKind = "user"
	OwnerGroup OwnerKind = "group"
)

func ParseOwnerKind(s string) (OwnerKind, error) {
	switch kind := OwnerKind(s); kind {
	case OwnerUser, OwnerGroup:
		return kind, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidOwnerKind, s)
	}
}

type OwnerRef struct {
	Kind OwnerKind
	ID   string
}

type User struct {
	TraQID string
}

type Group struct {
	ID       string
	AdminIDs []string
}
