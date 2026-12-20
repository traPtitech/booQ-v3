package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestParseOwnerKind(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.OwnerKind
		wantErr error
	}{
		{
			name:  "success: user",
			input: "user",
			want:  domain.OwnerUser,
		},
		{
			name:  "success: group",
			input: "group",
			want:  domain.OwnerGroup,
		},
		{
			name:    "failure: empty string",
			input:   "",
			wantErr: domain.ErrInvalidOwnerKind,
		},
		{
			name:    "failure: unknown value",
			input:   "unknown",
			wantErr: domain.ErrInvalidOwnerKind,
		},
		{
			name:    "failure: uppercase",
			input:   "USER",
			wantErr: domain.ErrInvalidOwnerKind,
		},
		{
			name:    "failure: surrounding spaces",
			input:   " user ",
			wantErr: domain.ErrInvalidOwnerKind,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.ParseOwnerKind(tc.input)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGroupIsAdmin(t *testing.T) {
	tests := []struct {
		name     string
		adminIDs []string
		userID   string
		want     bool
	}{
		{
			name:     "success: only admin",
			adminIDs: []string{"alice"},
			userID:   "alice",
			want:     true,
		},
		{
			name:     "success: one of multiple admins",
			adminIDs: []string{"alice", "bob"},
			userID:   "bob",
			want:     true,
		},
		{
			name:     "success: not an admin",
			adminIDs: []string{"alice", "bob"},
			userID:   "carol",
			want:     false,
		},
		{
			name:     "success: empty admin list",
			adminIDs: []string{},
			userID:   "alice",
			want:     false,
		},
		{
			name:     "success: nil admin list",
			adminIDs: nil,
			userID:   "alice",
			want:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			group := domain.Group{
				ID:       "traP",
				AdminIDs: tc.adminIDs,
			}

			assert.Equal(t, tc.want, group.IsAdmin(tc.userID))
		})
	}
}
