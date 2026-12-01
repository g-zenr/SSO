package policy

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed policy repository.
func NewPGRepo(pool *pgxpool.Pool) *PGRepo { return &PGRepo{pool: pool} }

func (r *PGRepo) withTenant(ctx context.Context, tenantID string, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true)", tenantID); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PGRepo) CreatePolicy(ctx context.Context, p Policy) (Policy, error) {
	err := r.withTenant(ctx, p.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into policy.policies (tenant_id, key, name, description, created_by) values ($1,$2,$3,$4,$5)
			 returning id, created_at, updated_at`,
			p.TenantID, p.Key, p.Name, p.Description, nullable(p.CreatedBy)).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	})
	if isUnique(err) {
		return Policy{}, ErrConflict
	}
	return p, err
}

func (r *PGRepo) GetPolicy(ctx context.Context, tenantID, id string) (Policy, error) {
	var p Policy
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, tenant_id::text, key, name, coalesce(description,''), status,
			        coalesce(created_by::text,''), created_at, updated_at
			 from policy.policies where id=$1`, id,
		).Scan(&p.ID, &p.TenantID, &p.Key, &p.Name, &p.Description, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Policy{}, ErrNotFound
	}
	return p, err
}

func (r *PGRepo) ListPolicies(ctx context.Context, tenantID string) ([]Policy, error) {
	var out []Policy
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, tenant_id::text, key, name, coalesce(description,''), status,
			        coalesce(created_by::text,''), created_at, updated_at from policy.policies order by key`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p Policy
			if err := rows.Scan(&p.ID, &p.TenantID, &p.Key, &p.Name, &p.Description, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) NextVersion(ctx context.Context, tenantID, policyID string) (int, error) {
	var max int
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(max(version),0) from policy.policy_versions where policy_id=$1`, policyID).Scan(&max)
	})
	return max, err
}

func (r *PGRepo) CreateVersion(ctx context.Context, tenantID string, v Version) (Version, error) {
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into policy.policy_versions (policy_id, version, conditions, rego_source, status)
			 values ($1,$2,$3,$4,$5) returning id, created_at`,
			v.PolicyID, v.Version, v.Conditions, v.RegoSource, v.Status).Scan(&v.ID, &v.CreatedAt)
	})
	return v, err
}

func (r *PGRepo) GetVersion(ctx context.Context, tenantID, versionID string) (Version, error) {
	var v Version
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, policy_id::text, version, conditions, rego_source, status,
			        coalesce(approved_by::text,''), published_at, created_at
			 from policy.policy_versions where id=$1`, versionID,
		).Scan(&v.ID, &v.PolicyID, &v.Version, &v.Conditions, &v.RegoSource, &v.Status, &v.ApprovedBy, &v.PublishedAt, &v.CreatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	return v, err
}

func (r *PGRepo) ListVersions(ctx context.Context, tenantID, policyID string) ([]Version, error) {
	var out []Version
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, policy_id::text, version, conditions, rego_source, status,
			        coalesce(approved_by::text,''), published_at, created_at
			 from policy.policy_versions where policy_id=$1 order by version`, policyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v Version
			if err := rows.Scan(&v.ID, &v.PolicyID, &v.Version, &v.Conditions, &v.RegoSource, &v.Status, &v.ApprovedBy, &v.PublishedAt, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) SetVersionStatus(ctx context.Context, tenantID, versionID, status string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update policy.policy_versions set status=$1 where id=$2`, status, versionID)
		return err
	})
}

func (r *PGRepo) GetPublished(ctx context.Context, tenantID, policyID string) (Version, error) {
	var v Version
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, policy_id::text, version, conditions, rego_source, status,
			        coalesce(approved_by::text,''), published_at, created_at
			 from policy.policy_versions where policy_id=$1 and status='published'`, policyID,
		).Scan(&v.ID, &v.PolicyID, &v.Version, &v.Conditions, &v.RegoSource, &v.Status, &v.ApprovedBy, &v.PublishedAt, &v.CreatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNoPublished
	}
	return v, err
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}