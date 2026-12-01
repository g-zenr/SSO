package sessions

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed session repository.
func NewPGRepo(pool *pgxpool.Pool) *PGRepo { return &PGRepo{pool: pool} }

func (r *PGRepo) Create(ctx context.Context, s Session) (Session, error) {
	// Sessions are tenant-scoped; set context then insert.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Session{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true)", s.TenantID); err != nil {
		return Session{}, err
	}
	err = tx.QueryRow(ctx,
		`insert into iam.sessions (tenant_id, subject_id, application, created_at, expires_at)
		 values ($1,$2,$3,$4,$5) returning id`,
		s.TenantID, s.SubjectID, s.Application, s.CreatedAt, s.ExpiresAt).Scan(&s.ID)
	if err != nil {
		return Session{}, err
	}
	return s, tx.Commit(ctx)
}

func (r *PGRepo) Get(ctx context.Context, tenantID, id string) (Session, error) {
	var s Session
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Session{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true)", tenantID); err != nil {
		return Session{}, err
	}
	err = tx.QueryRow(ctx,
		`select id, tenant_id::text, subject_id::text, application, created_at, expires_at, revoked_at
		 from iam.sessions where id=$1`, id,
	).Scan(&s.ID, &s.TenantID, &s.SubjectID, &s.Application, &s.CreatedAt, &s.ExpiresAt, &s.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	return s, tx.Commit(ctx)
}

func (r *PGRepo) List(ctx context.Context, tenantID, subjectID string) ([]Session, error) {
	var out []Session
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true)", tenantID); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx,
		`select id, tenant_id::text, subject_id::text, application, created_at, expires_at, revoked_at
		 from iam.sessions where ($1='' or subject_id::text=$1) order by created_at desc`, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.TenantID, &s.SubjectID, &s.Application, &s.CreatedAt, &s.ExpiresAt, &s.RevokedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit(ctx)
}

func (r *PGRepo) Revoke(ctx context.Context, tenantID, id string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true)", tenantID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `update iam.sessions set revoked_at=$1 where id=$2 and revoked_at is null`, time.Now(), id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}