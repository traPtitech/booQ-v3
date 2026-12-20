package domain

import (
	"context"
	"fmt"
	"slices"
)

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

func (g Group) IsAdmin(userID string) bool {
	return slices.Contains(g.AdminIDs, userID)
}

type GroupRepository interface {
	GetByID(ctx context.Context, id string) (*Group, error)
	List(ctx context.Context) ([]*Group, error)
	ListByAdminID(ctx context.Context, adminID string) ([]*Group, error)
	Create(ctx context.Context, group *Group) (*Group, error)
	AddAdmin(ctx context.Context, groupID, userID string) error
	RemoveAdmin(ctx context.Context, groupID, userID string) error
}
