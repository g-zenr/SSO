package governance

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed governance repository.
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

func (r *PGRepo) Create(ctx context.Context, a AccessRequest) (AccessRequest, error) {
	err := r.withTenant(ctx, a.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into governance.access_requests (tenant_id, requester_id, role_id, reason, status, expires_at)
			 values ($1,$2,$3,$4,$5,$6) returning id, created_at, updated_at`,
			a.TenantID, a.RequesterID, a.RoleID, a.Reason, a.Status, a.ExpiresAt).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	})
	return a, err
}

func (r *PGRepo) Get(ctx context.Context, tenantID, id string) (AccessRequest, error) {
	var a AccessRequest
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, tenant_id::text, requester_id::text, role_id::text, reason, status,
			        coalesce(approver_id::text,''), expires_at, created_at, updated_at
			 from governance.access_requests where id=$1`, id,
		).Scan(&a.ID, &a.TenantID, &a.RequesterID, &a.RoleID, &a.Reason, &a.Status, &a.ApproverID, &a.ExpiresAt, &a.CreatedAt, &a.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return AccessRequest{}, ErrNotFound
	}
	return a, err
}

func (r *PGRepo) List(ctx context.Context, tenantID, status string) ([]AccessRequest, error) {
	var out []AccessRequest
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, tenant_id::text, requester_id::text, role_id::text, reason, status,
			        coalesce(approver_id::text,''), expires_at, created_at, updated_at
			 from governance.access_requests where ($1='' or status=$1) order by created_at desc`, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a AccessRequest
			if err := rows.Scan(&a.ID, &a.TenantID, &a.RequesterID, &a.RoleID, &a.Reason, &a.Status, &a.ApproverID, &a.ExpiresAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) SetStatus(ctx context.Context, tenantID, id, status, approverID string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`update governance.access_requests set status=$1, approver_id=$2, updated_at=$3 where id=$4`,
			status, nullable(approverID), time.Now(), id)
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