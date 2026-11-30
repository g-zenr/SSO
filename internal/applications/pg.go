package applications

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx. Every
// tenant-scoped call runs inside a transaction that sets app.tenant_id so RLS
// enforces isolation (TEN-004).
type PGRepo struct {
	pool *pgxpool.Pool
}

// NewPGRepo builds a pgx-backed repository using the restricted runtime role.
func NewPGRepo(pool *pgxpool.Pool) *PGRepo { return &PGRepo{pool: pool} }

// withTenant runs fn inside a transaction with the tenant context set.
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

func (r *PGRepo) Create(ctx context.Context, a Application) (Application, error) {
	err := r.withTenant(ctx, a.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into iam.applications (tenant_id, slug, name, description, client_type, redirect_uris, scopes)
			 values ($1,$2,$3,$4,$5,$6,$7)
			 returning id, status, created_at, updated_at`,
			a.TenantID, a.Slug, a.Name, a.Description, a.ClientType, a.RedirectURIs, a.Scopes,
		).Scan(&a.ID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	})
	if err != nil {
		if isUnique(err) {
			return Application{}, ErrConflict
		}
		return Application{}, err
	}
	return a, nil
}

func (r *PGRepo) Get(ctx context.Context, tenantID, id string) (Application, error) {
	var a Application
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, tenant_id, slug, name, coalesce(description,''), coalesce(provider_client_id,''),
			        client_type, redirect_uris, scopes, status, created_at, updated_at
			 from iam.applications where id = $1`, id,
		).Scan(&a.ID, &a.TenantID, &a.Slug, &a.Name, &a.Description, &a.ProviderClientID,
			&a.ClientType, &a.RedirectURIs, &a.Scopes, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Application{}, ErrNotFound
	}
	return a, err
}

func (r *PGRepo) List(ctx context.Context, tenantID string, limit, offset int) ([]Application, int, error) {
	var apps []Application
	var total int
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select count(*) from iam.applications`).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`select id, tenant_id, slug, name, coalesce(description,''), coalesce(provider_client_id,''),
			        client_type, redirect_uris, scopes, status, created_at, updated_at
			 from iam.applications order by created_at desc limit $1 offset $2`, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a Application
			if err := rows.Scan(&a.ID, &a.TenantID, &a.Slug, &a.Name, &a.Description, &a.ProviderClientID,
				&a.ClientType, &a.RedirectURIs, &a.Scopes, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
				return err
			}
			apps = append(apps, a)
		}
		return rows.Err()
	})
	return apps, total, err
}

func (r *PGRepo) Update(ctx context.Context, a Application) (Application, error) {
	err := r.withTenant(ctx, a.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`update iam.applications
			 set name=$1, description=$2, redirect_uris=$3, scopes=$4
			 where id=$5 and tenant_id=$6
			 returning updated_at`,
			a.Name, a.Description, a.RedirectURIs, a.Scopes, a.ID, a.TenantID,
		).Scan(&a.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Application{}, ErrNotFound
	}
	return a, err
}

func (r *PGRepo) SetStatus(ctx context.Context, tenantID, id, status string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update iam.applications set status=$1 where id=$2 and tenant_id=$3`, status, id, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (r *PGRepo) CreateServicePrincipal(ctx context.Context, sp ServicePrincipal) (ServicePrincipal, error) {
	err := r.withTenant(ctx, sp.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into iam.service_principals (tenant_id, application_id, name, secret_hash, secret_prefix, expires_at)
			 values ($1,$2,$3,$4,$5,$6) returning id, created_at`,
			sp.TenantID, nullable(sp.ApplicationID), sp.Name, sp.SecretHash, sp.SecretPrefix, sp.ExpiresAt,
		).Scan(&sp.ID, &sp.CreatedAt)
	})
	return sp, err
}

func (r *PGRepo) ListServicePrincipals(ctx context.Context, tenantID, applicationID string) ([]ServicePrincipal, error) {
	var out []ServicePrincipal
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, tenant_id, coalesce(application_id::text,''), name, secret_prefix, expires_at, revoked_at, created_at
			 from iam.service_principals where ($1 = '' or application_id::text = $1) order by created_at desc`,
			applicationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sp ServicePrincipal
			if err := rows.Scan(&sp.ID, &sp.TenantID, &sp.ApplicationID, &sp.Name, &sp.SecretPrefix,
				&sp.ExpiresAt, &sp.RevokedAt, &sp.CreatedAt); err != nil {
				return err
			}
			out = append(out, sp)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) RevokeServicePrincipal(ctx context.Context, tenantID, id string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`update iam.service_principals set revoked_at = $1 where id=$2 and tenant_id=$3 and revoked_at is null`,
			time.Now(), id, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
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