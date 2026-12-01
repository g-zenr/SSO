package orgs

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed org repository.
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

func (r *PGRepo) CreateOrg(ctx context.Context, o Organization) (Organization, error) {
	err := r.withTenant(ctx, o.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into iam.organizations (tenant_id, name, parent_id) values ($1,$2,$3) returning id`,
			o.TenantID, o.Name, nullable(o.ParentID)).Scan(&o.ID)
	})
	return o, err
}

func (r *PGRepo) ListOrgs(ctx context.Context, tenantID string) ([]Organization, error) {
	var out []Organization
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, tenant_id::text, name, coalesce(parent_id::text,'') from iam.organizations order by name`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var o Organization
			if err := rows.Scan(&o.ID, &o.TenantID, &o.Name, &o.ParentID); err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) CreateDepartment(ctx context.Context, d Department) (Department, error) {
	err := r.withTenant(ctx, d.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into iam.departments (tenant_id, organization_id, name) values ($1,$2,$3) returning id`,
			d.TenantID, nullable(d.OrganizationID), d.Name).Scan(&d.ID)
	})
	return d, err
}

func (r *PGRepo) ListDepartments(ctx context.Context, tenantID string) ([]Department, error) {
	var out []Department
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, tenant_id::text, coalesce(organization_id::text,''), name from iam.departments order by name`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d Department
			if err := rows.Scan(&d.ID, &d.TenantID, &d.OrganizationID, &d.Name); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) CreateGroup(ctx context.Context, g Group) (Group, error) {
	err := r.withTenant(ctx, g.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into iam.groups (tenant_id, name) values ($1,$2) returning id`, g.TenantID, g.Name).Scan(&g.ID)
	})
	if isUnique(err) {
		return Group{}, ErrConflict
	}
	return g, err
}

func (r *PGRepo) ListGroups(ctx context.Context, tenantID string) ([]Group, error) {
	var out []Group
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, tenant_id::text, name from iam.groups order by name`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g Group
			if err := rows.Scan(&g.ID, &g.TenantID, &g.Name); err != nil {
				return err
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) AddGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`insert into iam.group_members (group_id, profile_id, tenant_id) values ($1,$2,$3) on conflict do nothing`,
			groupID, profileID, tenantID)
		return err
	})
}

func (r *PGRepo) ListGroupMembers(ctx context.Context, tenantID, groupID string) ([]string, error) {
	var out []string
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select profile_id::text from iam.group_members where group_id=$1`, groupID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid string
			if err := rows.Scan(&pid); err != nil {
				return err
			}
			out = append(out, pid)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) RemoveGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `delete from iam.group_members where group_id=$1 and profile_id=$2`, groupID, profileID)
		return err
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