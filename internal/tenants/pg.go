package tenants

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
// Reads are tenant-scoped via RLS. Create is a platform operation: under the
// restricted runtime role it will be denied (tenants are platform-seeded).
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed tenant repository.
func NewPGRepo(pool *pgxpool.Pool) *PGRepo { return &PGRepo{pool: pool} }

func (r *PGRepo) Create(ctx context.Context, t Tenant) (Tenant, error) {
	// Tenant creation is a platform-admin operation; runtime role lacks INSERT.
	err := r.pool.QueryRow(ctx,
		`insert into iam.tenants (slug, name, status) values ($1,$2,$3) returning id, created_at`,
		t.Slug, t.Name, t.Status,
	).Scan(&t.ID, &t.CreatedAt)
	return t, err
}

func (r *PGRepo) Get(ctx context.Context, id string) (Tenant, error) {
	var t Tenant
	err := r.pool.QueryRow(ctx,
		`select id, slug, name, status, created_at from iam.tenants where id=$1`, id,
	).Scan(&t.ID, &t.Slug, &t.Name, &t.Status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Tenant{}, ErrNotFound
	}
	return t, err
}

func (r *PGRepo) List(ctx context.Context) ([]Tenant, error) {
	rows, err := r.pool.Query(ctx, `select id, slug, name, status, created_at from iam.tenants`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *PGRepo) IsActiveMember(ctx context.Context, tenantID, profileID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`select exists(select 1 from iam.memberships where tenant_id=$1 and profile_id=$2 and status='active')`,
		tenantID, profileID,
	).Scan(&exists)
	return exists, err
}