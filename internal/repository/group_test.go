package repository

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
)

func TestGroupRepositoryGetByID(t *testing.T) {
	ctx := t.Context()
	db := setupTestDB(t)
	repo := NewGroupRepository(db)

	_, err := db.ExecContext(ctx, `
		INSERT INTO owner_groups (id) VALUES ('project'), ('traP'), ('empty')`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO group_admins (group_id, user_id)
		VALUES ('project', 'alice'), ('traP', 'bob'), ('traP', 'alice')`)
	require.NoError(t, err)

	tests := []struct {
		name    string
		id      string
		want    *domain.Group
		wantErr error
	}{
		{
			name: "success: one admin",
			id:   "project",
			want: &domain.Group{
				ID:       "project",
				AdminIDs: []string{"alice"},
			},
		},
		{
			name: "success: multiple admins ordered by user ID",
			id:   "traP",
			want: &domain.Group{
				ID:       "traP",
				AdminIDs: []string{"alice", "bob"},
			},
		},
		{
			name: "success: no admins",
			id:   "empty",
			want: &domain.Group{
				ID:       "empty",
				AdminIDs: []string{},
			},
		},
		{
			name:    "failure: unknown group",
			id:      "missing",
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.GetByID(t.Context(), tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGroupRepositoryList(t *testing.T) {
	tests := []struct {
		name string
		seed bool
		want []*domain.Group
	}{
		{
			name: "success: all groups and admins ordered by ID",
			seed: true,
			want: []*domain.Group{
				{
					ID:       "empty",
					AdminIDs: []string{},
				},
				{
					ID:       "project",
					AdminIDs: []string{"alice"},
				},
				{
					ID:       "traP",
					AdminIDs: []string{"alice", "bob"},
				},
			},
		},
		{
			name: "success: no groups",
			want: []*domain.Group{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewGroupRepository(db)

			if tc.seed {
				_, err := db.ExecContext(ctx, `
					INSERT INTO owner_groups (id) VALUES ('traP'), ('empty'), ('project')`)
				require.NoError(t, err)

				_, err = db.ExecContext(ctx, `
					INSERT INTO group_admins (group_id, user_id)
					VALUES ('traP', 'bob'), ('project', 'alice'), ('traP', 'alice')`)
				require.NoError(t, err)
			}

			got, err := repo.List(ctx)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGroupRepositoryListByAdminID(t *testing.T) {
	ctx := t.Context()
	db := setupTestDB(t)
	repo := NewGroupRepository(db)

	_, err := db.ExecContext(ctx, `
		INSERT INTO owner_groups (id) VALUES ('traP'), ('project'), ('other'), ('empty')`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO group_admins (group_id, user_id)
		VALUES ('traP', 'bob'), ('project', 'alice'), ('traP', 'alice'), ('other', 'carol')`)
	require.NoError(t, err)

	tests := []struct {
		name    string
		adminID string
		want    []*domain.Group
	}{
		{
			name:    "success: include all admins of matching groups",
			adminID: "alice",
			want: []*domain.Group{
				{
					ID:       "project",
					AdminIDs: []string{"alice"},
				},
				{
					ID:       "traP",
					AdminIDs: []string{"alice", "bob"},
				},
			},
		},
		{
			name:    "success: no matching groups",
			adminID: "dave",
			want:    []*domain.Group{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.ListByAdminID(t.Context(), tc.adminID)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGroupRepositoryCreate(t *testing.T) {
	tests := []struct {
		name    string
		input   domain.Group
		want    *domain.Group
		wantErr error
	}{
		{
			name: "success: create group with initial admins",
			input: domain.Group{
				ID:       "project",
				AdminIDs: []string{"bob", "alice"},
			},
			want: &domain.Group{
				ID:       "project",
				AdminIDs: []string{"alice", "bob"},
			},
		},
		{
			name: "success: create group without admins",
			input: domain.Group{
				ID: "project",
			},
			want: &domain.Group{
				ID:       "project",
				AdminIDs: []string{},
			},
		},
		{
			name: "failure: duplicate group ID",
			input: domain.Group{
				ID:       "traP",
				AdminIDs: []string{"bob"},
			},
			wantErr: domain.ErrGroupAlreadyExists,
		},
		{
			name: "failure: duplicate initial admin rolls back group creation",
			input: domain.Group{
				ID:       "project",
				AdminIDs: []string{"alice", "alice"},
			},
			wantErr: domain.ErrGroupAdminAlreadyExists,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewGroupRepository(db)
			manager := NewTxManager(db, func(tx *sql.Tx) domain.GroupRepository {
				return NewGroupRepository(tx)
			})

			_, err := db.ExecContext(ctx, "INSERT INTO owner_groups (id) VALUES ('traP')")
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, "INSERT INTO group_admins (group_id, user_id) VALUES ('traP', 'alice')")
			require.NoError(t, err)

			var got *domain.Group
			err = manager.WithinTx(ctx, func(groups domain.GroupRepository) error {
				var err error
				got, err = groups.Create(ctx, &tc.input)
				return err
			})

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)

			saved, err := repo.GetByID(ctx, tc.input.ID)
			switch tc.wantErr {
			case domain.ErrGroupAdminAlreadyExists:
				require.ErrorIs(t, err, domain.ErrNotFound)
			case domain.ErrGroupAlreadyExists:
				require.NoError(t, err)
				assert.Equal(t, []string{"alice"}, saved.AdminIDs)
			default:
				require.NoError(t, err)
				assert.Equal(t, tc.want, saved)
			}
		})
	}
}

func TestGroupRepositoryAddAdmin(t *testing.T) {
	tests := []struct {
		name       string
		groupID    string
		userID     string
		wantAdmins []string
		wantErr    error
	}{
		{
			name:       "success: add another admin",
			groupID:    "traP",
			userID:     "carol",
			wantAdmins: []string{"alice", "bob", "carol"},
		},
		{
			name:       "failure: duplicate admin",
			groupID:    "traP",
			userID:     "alice",
			wantAdmins: []string{"alice", "bob"},
			wantErr:    domain.ErrGroupAdminAlreadyExists,
		},
		{
			name:       "failure: missing group",
			groupID:    "missing",
			userID:     "alice",
			wantAdmins: []string{"alice", "bob"},
			wantErr:    domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewGroupRepository(db)

			_, err := db.ExecContext(ctx, "INSERT INTO owner_groups (id) VALUES ('traP'), ('project')")
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
				INSERT INTO group_admins (group_id, user_id)
				VALUES ('traP', 'alice'), ('traP', 'bob'), ('project', 'alice'), ('project', 'carol')`)
			require.NoError(t, err)

			err = repo.AddAdmin(ctx, tc.groupID, tc.userID)
			require.ErrorIs(t, err, tc.wantErr)

			group, err := repo.GetByID(ctx, "traP")
			require.NoError(t, err)
			assert.Equal(t, tc.wantAdmins, group.AdminIDs)

			other, err := repo.GetByID(ctx, "project")
			require.NoError(t, err)
			assert.Equal(t, []string{"alice", "carol"}, other.AdminIDs)
		})
	}
}

func TestGroupRepositoryRemoveAdmin(t *testing.T) {
	tests := []struct {
		name       string
		groupID    string
		userID     string
		wantAdmins []string
		wantErr    error
	}{
		{
			name:       "success: remove only the specified admin",
			groupID:    "traP",
			userID:     "alice",
			wantAdmins: []string{"bob"},
		},
		{
			name:       "failure: user is not an admin",
			groupID:    "traP",
			userID:     "carol",
			wantAdmins: []string{"alice", "bob"},
			wantErr:    domain.ErrNotFound,
		},
		{
			name:       "failure: missing group",
			groupID:    "missing",
			userID:     "alice",
			wantAdmins: []string{"alice", "bob"},
			wantErr:    domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := setupTestDB(t)
			repo := NewGroupRepository(db)

			_, err := db.ExecContext(ctx, "INSERT INTO owner_groups (id) VALUES ('traP'), ('project')")
			require.NoError(t, err)

			_, err = db.ExecContext(ctx, `
				INSERT INTO group_admins (group_id, user_id)
				VALUES ('traP', 'alice'), ('traP', 'bob'), ('project', 'alice'), ('project', 'carol')`)
			require.NoError(t, err)

			err = repo.RemoveAdmin(ctx, tc.groupID, tc.userID)
			require.ErrorIs(t, err, tc.wantErr)

			group, err := repo.GetByID(ctx, "traP")
			require.NoError(t, err)
			assert.Equal(t, tc.wantAdmins, group.AdminIDs)

			other, err := repo.GetByID(ctx, "project")
			require.NoError(t, err)
			assert.Equal(t, []string{"alice", "carol"}, other.AdminIDs)
		})
	}
}
