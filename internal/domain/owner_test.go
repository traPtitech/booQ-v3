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
