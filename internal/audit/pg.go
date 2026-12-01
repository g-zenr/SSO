package audit

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production append-only Repository backed by Supabase Postgres.
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed audit repository.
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

func (r *PGRepo) Append(ctx context.Context, e Event) (Event, error) {
	err := r.withTenant(ctx, e.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into audit.security_events
			   (tenant_id, application_id, actor_id, action, resource, decision, correlation_id, policy_version_id, metadata)
			 values ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			 returning id, created_at`,
			e.TenantID, nullable(e.ApplicationID), nullable(e.ActorID), e.Action, nullable(e.Resource),
			nullIfEmpty(e.Decision), nullIfEmpty(e.CorrelationID), nullable(e.PolicyVersion), e.Metadata,
		).Scan(&e.ID, &e.CreatedAt)
	})
	return e, err
}

func (r *PGRepo) Search(ctx context.Context, tenantID string, f SearchFilter, limit, offset int) ([]Event, int, error) {
	var out []Event
	var total int
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`select count(*) from audit.security_events
			 where ($1='' or action=$1) and ($2='' or decision=$2) and ($3='' or actor_id::text=$3)
			   and ($4='' or correlation_id=$4)`,
			f.Action, f.Decision, f.ActorID, f.CorrelationID).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`select id, coalesce(tenant_id::text,''), coalesce(application_id::text,''), coalesce(actor_id::text,''),
			        action, coalesce(resource,''), coalesce(decision,''), coalesce(correlation_id,''),
			        coalesce(policy_version_id::text,''), metadata, created_at
			 from audit.security_events
			 where ($1='' or action=$1) and ($2='' or decision=$2) and ($3='' or actor_id::text=$3)
			   and ($4='' or correlation_id=$4)
			 order by created_at desc limit $5 offset $6`,
			f.Action, f.Decision, f.ActorID, f.CorrelationID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e Event
			if err := rows.Scan(&e.ID, &e.TenantID, &e.ApplicationID, &e.ActorID, &e.Action, &e.Resource,
				&e.Decision, &e.CorrelationID, &e.PolicyVersion, &e.Metadata, &e.CreatedAt); err != nil {
				return err
			}
			out = append(out, e)
		}
		return rows.Err()
	})
	return out, total, err
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}