package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestParseLendingPolicy(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.LendingPolicy
		wantErr error
	}{
		{
			name:  "success: immediate",
			input: "immediate",
			want:  domain.Immediate,
		},
		{
			name:  "success: approval_required",
			input: "approval_required",
			want:  domain.ApprovalRequired,
		},
		{
			name:  "success: disable",
			input: "disable",
			want:  domain.Disable,
		},
		{
			name:    "failure: empty string",
			input:   "",
			wantErr: domain.ErrInvalidPolicy,
		},
		{
			name:    "failure: unknown value",
			input:   "unknown",
			wantErr: domain.ErrInvalidPolicy,
		},
		{
			name:    "failure: uppercase",
			input:   "IMMEDIATE",
			wantErr: domain.ErrInvalidPolicy,
		},
		{
			name:    "failure: surrounding spaces",
			input:   " immediate ",
			wantErr: domain.ErrInvalidPolicy,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.ParseLendingPolicy(tc.input)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnershipKeyOwner(t *testing.T) {
	tests := []struct {
		name string
		key  domain.OwnershipKey
		want domain.OwnerRef
	}{
		{
			name: "success: user owner",
			key: domain.OwnershipKey{
				ItemID:    1,
				OwnerKind: domain.OwnerUser,
				OwnerID:   "alice",
			},
			want: domain.OwnerRef{
				Kind: domain.OwnerUser,
				ID:   "alice",
			},
		},
		{
			name: "success: group owner",
			key: domain.OwnershipKey{
				ItemID:    2,
				OwnerKind: domain.OwnerGroup,
				OwnerID:   "traP",
			},
			want: domain.OwnerRef{
				Kind: domain.OwnerGroup,
				ID:   "traP",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.key.Owner()

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnershipValidate(t *testing.T) {
	tests := []struct {
		name     string
		quantity int
		wantErr  error
	}{
		{
			name:     "success: positive quantity",
			quantity: 1,
		},
		{
			name:     "success: zero quantity",
			quantity: 0,
		},
		{
			name:     "failure: negative quantity",
			quantity: -1,
			wantErr:  domain.ErrInvalidQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ownership := domain.Ownership{
				Quantity: tc.quantity,
			}

			err := ownership.Validate()

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestOwnershipAvailability(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		borrowed int
		want     domain.Availability
	}{
		{
			name:     "success: no items borrowed",
			total:    3,
			borrowed: 0,
			want: domain.Availability{
				Total:     3,
				Borrowed:  0,
				Available: 3,
			},
		},
		{
			name:     "success: some items borrowed",
			total:    3,
			borrowed: 2,
			want: domain.Availability{
				Total:     3,
				Borrowed:  2,
				Available: 1,
			},
		},
		{
			name:     "success: all items borrowed",
			total:    3,
			borrowed: 3,
			want: domain.Availability{
				Total:     3,
				Borrowed:  3,
				Available: 0,
			},
		},
		{
			name:     "success: no items owned",
			total:    0,
			borrowed: 0,
			want:     domain.Availability{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ownership := domain.Ownership{
				Quantity: tc.total,
			}

			got := ownership.Availability(tc.borrowed)

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOwnershipRequirePolicy(t *testing.T) {
	tests := []struct {
		name     string
		policy   domain.LendingPolicy
		required domain.LendingPolicy
		wantErr  error
	}{
		{
			name:     "success: immediate lending allowed",
			policy:   domain.Immediate,
			required: domain.Immediate,
		},
		{
			name:     "success: approval required",
			policy:   domain.ApprovalRequired,
			required: domain.ApprovalRequired,
		},
		{
			name:     "failure: immediate lending requires approval",
			policy:   domain.ApprovalRequired,
			required: domain.Immediate,
			wantErr:  domain.ErrInvalidPolicy,
		},
		{
			name:     "failure: approval not required",
			policy:   domain.Immediate,
			required: domain.ApprovalRequired,
			wantErr:  domain.ErrInvalidPolicy,
		},
		{
			name:     "failure: disabled lending takes precedence over policy mismatch",
			policy:   domain.Disable,
			required: domain.Immediate,
			wantErr:  domain.ErrLendingDisabled,
		},
		{
			name:     "failure: disabled lending even when policies match",
			policy:   domain.Disable,
			required: domain.Disable,
			wantErr:  domain.ErrLendingDisabled,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ownership := domain.Ownership{
				Policy: tc.policy,
			}

			err := ownership.RequirePolicy(tc.required)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestOwnershipCheckQuantity(t *testing.T) {
	tests := []struct {
		name      string
		total     int
		borrowed  int
		requested int
		wantErr   error
	}{
		{
			name:      "success: request less than available",
			total:     3,
			borrowed:  1,
			requested: 1,
		},
		{
			name:      "success: request exactly the available quantity",
			total:     3,
			borrowed:  1,
			requested: 2,
		},
		{
			name:      "failure: zero requested",
			total:     3,
			borrowed:  0,
			requested: 0,
			wantErr:   domain.ErrInvalidQuantity,
		},
		{
			name:      "failure: negative quantity requested",
			total:     3,
			borrowed:  0,
			requested: -1,
			wantErr:   domain.ErrInvalidQuantity,
		},
		{
			name:      "failure: request exceeds available quantity",
			total:     3,
			borrowed:  1,
			requested: 3,
			wantErr:   domain.ErrInsufficientQuantity,
		},
		{
			name:      "failure: all items borrowed",
			total:     3,
			borrowed:  3,
			requested: 1,
			wantErr:   domain.ErrInsufficientQuantity,
		},
		{
			name:      "failure: invalid quantity takes precedence over insufficient stock",
			total:     2,
			borrowed:  3,
			requested: 0,
			wantErr:   domain.ErrInvalidQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ownership := domain.Ownership{
				Quantity: tc.total,
			}

			err := ownership.CheckQuantity(tc.requested, tc.borrowed)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestOwnershipChangeSettings(t *testing.T) {
	key := domain.OwnershipKey{
		ItemID:    1,
		OwnerKind: domain.OwnerUser,
		OwnerID:   "alice",
	}
	original := domain.Ownership{
		Key:      key,
		Quantity: 3,
		Policy:   domain.Immediate,
		Memo:     "本棚",
	}

	tests := []struct {
		name     string
		quantity int
		policy   domain.LendingPolicy
		memo     string
		borrowed int
		want     domain.Ownership
		wantErr  error
	}{
		{
			name:     "success: reduce quantity to borrowed quantity",
			quantity: 2,
			policy:   domain.ApprovalRequired,
			memo:     "倉庫",
			borrowed: 2,
			want: domain.Ownership{
				Key:      key,
				Quantity: 2,
				Policy:   domain.ApprovalRequired,
				Memo:     "倉庫",
			},
		},
		{
			name:     "success: set quantity to zero when nothing is borrowed",
			quantity: 0,
			policy:   domain.Disable,
			want: domain.Ownership{
				Key:      key,
				Quantity: 0,
				Policy:   domain.Disable,
			},
		},
		{
			name:     "failure: negative quantity",
			quantity: -1,
			policy:   domain.Immediate,
			wantErr:  domain.ErrInvalidQuantity,
		},
		{
			name:     "failure: quantity below borrowed quantity",
			quantity: 1,
			policy:   domain.Immediate,
			borrowed: 2,
			wantErr:  domain.ErrInsufficientQuantity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := original
			got, err := current.ChangeSettings(tc.quantity, tc.policy, tc.memo, tc.borrowed)

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, original, current)
		})
	}
}
