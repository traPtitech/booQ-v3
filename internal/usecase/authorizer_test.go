package usecase_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/auth"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestRequireOwnerUser(t *testing.T) {
	tests := []struct {
		name    string
		actor   string
		ownerID string
		wantErr error
	}{
		{
			name:    "success: individual owner",
			actor:   "alice",
			ownerID: "alice",
		},
		{
			name:    "failure: another user",
			actor:   "bob",
			ownerID: "alice",
			wantErr: domain.ErrForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := auth.WithUserID(t.Context(), tc.actor)
			owner := domain.OwnerRef{Kind: domain.OwnerUser, ID: tc.ownerID}

			groups := mock_domain.NewMockGroupRepository(gomock.NewController(t))
			authorizer := usecase.NewAuthorizer(groups)

			err := authorizer.RequireOwner(ctx, owner)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRequireOwnerGroup(t *testing.T) {
	owner := domain.OwnerRef{Kind: domain.OwnerGroup, ID: "traP"}
	group := &domain.Group{
		ID:       owner.ID,
		AdminIDs: []string{"alice", "bob"},
	}
	errGet := errors.New("group lookup failed")

	tests := []struct {
		name    string
		actor   string
		group   *domain.Group
		getErr  error
		wantErr error
	}{
		{
			name:  "success: group admin",
			actor: "bob",
			group: group,
		},
		{
			name:    "failure: not a group admin",
			actor:   "carol",
			group:   group,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: actor matches group ID but is not an admin",
			actor:   "traP",
			group:   group,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: unknown group",
			actor:   "alice",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: wrapped group not found",
			actor:   "alice",
			getErr:  fmt.Errorf("get group: %w", domain.ErrNotFound),
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: repository error",
			actor:   "alice",
			getErr:  errGet,
			wantErr: errGet,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := auth.WithUserID(t.Context(), tc.actor)
			groups := mock_domain.NewMockGroupRepository(gomock.NewController(t))
			groups.EXPECT().
				GetByID(ctx, owner.ID).
				Return(tc.group, tc.getErr)

			authorizer := usecase.NewAuthorizer(groups)
			err := authorizer.RequireOwner(ctx, owner)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestRequireOwnerInvalidInput(t *testing.T) {
	groupOwner := domain.OwnerRef{Kind: domain.OwnerGroup, ID: "traP"}

	tests := []struct {
		name         string
		actor        string
		missingActor bool
		owner        domain.OwnerRef
		wantErr      error
	}{
		{
			name:         "failure: no user in context",
			missingActor: true,
			owner:        groupOwner,
			wantErr:      domain.ErrForbidden,
		},
		{
			name:    "failure: empty actor",
			actor:   "",
			owner:   groupOwner,
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: empty group ID",
			actor:   "alice",
			owner:   domain.OwnerRef{Kind: domain.OwnerGroup},
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: empty actor and user ID",
			actor:   "",
			owner:   domain.OwnerRef{Kind: domain.OwnerUser},
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "failure: invalid owner kind",
			actor:   "alice",
			owner:   domain.OwnerRef{Kind: "unknown", ID: "alice"},
			wantErr: domain.ErrInvalidOwnerKind,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			if !tc.missingActor {
				ctx = auth.WithUserID(ctx, tc.actor)
			}

			groups := mock_domain.NewMockGroupRepository(gomock.NewController(t))

			authorizer := usecase.NewAuthorizer(groups)
			err := authorizer.RequireOwner(ctx, tc.owner)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
