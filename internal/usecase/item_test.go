package usecase_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestCreateItem(t *testing.T) {
	errCreate := errors.New("create failed")

	tests := []struct {
		name     string
		input    domain.Item
		wantSave domain.Item
		repoErr  error
		want     *domain.Item
		wantErr  error
	}{
		{
			name: "success: create without tags",
			input: domain.Item{
				Name: "本",
			},
			wantSave: domain.Item{
				Name: "本",
			},
			want: &domain.Item{
				ID:   42,
				Name: "本",
			},
		},
		{
			name: "success: remove duplicate tags before saving",
			input: domain.Item{
				Name: "本",
				Tags: []string{"Go", "入門", "Go"},
			},
			wantSave: domain.Item{
				Name: "本",
				Tags: []string{"Go", "入門"},
			},
			want: &domain.Item{
				ID:   42,
				Name: "本",
				Tags: []string{"Go", "入門"},
			},
		},
		{
			name: "failure: repository error",
			input: domain.Item{
				Name: "本",
			},
			wantSave: domain.Item{
				Name: "本",
			},
			repoErr: errCreate,
			wantErr: errCreate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_domain.NewMockItemRepository(gomock.NewController(t))
			repo.EXPECT().
				Create(t.Context(), tc.wantSave).
				Return(tc.want, tc.repoErr)

			u := usecase.NewItemUseCase(repo)
			got, err := u.CreateItem(t.Context(), tc.input)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGetItemDetailByID(t *testing.T) {
	tests := []struct {
		name     string
		id       int
		skipRepo bool
		repoErr  error
		want     *domain.ItemDetail
		wantErr  error
	}{
		{
			name: "success: existing item",
			id:   42,
			want: &domain.ItemDetail{
				Item: &domain.Item{
					ID:   42,
					Name: "本",
				},
			},
		},
		{
			name:     "failure: negative ID",
			id:       -1,
			skipRepo: true,
			wantErr:  domain.ErrInvalidItemID,
		},
		{
			name:    "failure: item not found",
			id:      42,
			repoErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_domain.NewMockItemRepository(gomock.NewController(t))
			if !tc.skipRepo {
				repo.EXPECT().
					GetDetailByID(t.Context(), tc.id).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewItemUseCase(repo)
			got, err := u.GetItemDetailByID(t.Context(), tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUpdateItem(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.Item
		wantSave *domain.Item
		repoErr  error
		want     *domain.Item
		wantErr  error
	}{
		{
			name: "success: omit ISBN and tags",
			input: domain.Item{
				ID:   42,
				Name: "本",
			},
			wantSave: &domain.Item{
				ID:   42,
				Name: "本",
			},
			want: &domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new("9784041026403"),
				Tags: []string{"小説"},
			},
		},
		{
			name: "success: clear ISBN and tags",
			input: domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new(""),
				Tags: []string{},
			},
			wantSave: &domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new(""),
				Tags: []string{},
			},
			want: &domain.Item{
				ID:   42,
				Name: "本",
			},
		},
		{
			name: "success: replace ISBN and deduplicate tags",
			input: domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new("9784041026403"),
				Tags: []string{"小説", "小説"},
			},
			wantSave: &domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new("9784041026403"),
				Tags: []string{"小説"},
			},
			want: &domain.Item{
				ID:   42,
				Name: "本",
				ISBN: new("9784041026403"),
				Tags: []string{"小説"},
			},
		},
		{
			name: "failure: zero ID",
			input: domain.Item{
				ID:   0,
				Name: "本",
			},
			wantErr: domain.ErrInvalidItemID,
		},
		{
			name: "failure: item not found",
			input: domain.Item{
				ID:   42,
				Name: "本",
			},
			wantSave: &domain.Item{
				ID:   42,
				Name: "本",
			},
			repoErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_domain.NewMockItemRepository(gomock.NewController(t))
			if tc.wantSave != nil {
				repo.EXPECT().
					Update(t.Context(), *tc.wantSave).
					Return(tc.want, tc.repoErr)
			}

			u := usecase.NewItemUseCase(repo)
			got, err := u.UpdateItem(t.Context(), tc.input)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDeleteItem(t *testing.T) {
	tests := []struct {
		name     string
		id       int
		skipRepo bool
		repoErr  error
		wantErr  error
	}{
		{
			name: "success: delete unused item",
			id:   42,
		},
		{
			name:     "failure: zero ID",
			id:       0,
			skipRepo: true,
			wantErr:  domain.ErrInvalidItemID,
		},
		{
			name:    "failure: item not found",
			id:      42,
			repoErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: active loan or pending request",
			id:      42,
			repoErr: domain.ErrOwnershipInUse,
			wantErr: domain.ErrOwnershipInUse,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_domain.NewMockItemRepository(gomock.NewController(t))
			if !tc.skipRepo {
				repo.EXPECT().
					Delete(t.Context(), tc.id).
					Return(tc.repoErr)
			}

			u := usecase.NewItemUseCase(repo)
			err := u.DeleteItem(t.Context(), tc.id)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
