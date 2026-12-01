package rbac

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGRepo is the production Repository backed by Supabase Postgres via pgx.
// Tenant-scoped calls run in a transaction with app.tenant_id set (RLS).
type PGRepo struct{ pool *pgxpool.Pool }

// NewPGRepo builds a pgx-backed repository using the restricted runtime role.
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

func (r *PGRepo) UpsertPermission(ctx context.Context, p Permission) (Permission, error) {
	err := r.pool.QueryRow(ctx,
		`insert into authz.permissions (key, module, resource, action, description, is_guardrail)
		 values ($1,$2,$3,$4,$5,$6)
		 on conflict (key) do update set module=excluded.module, resource=excluded.resource,
		   action=excluded.action, description=excluded.description, is_guardrail=excluded.is_guardrail
		 returning id`,
		p.Key, p.Module, p.Resource, p.Action, p.Description, p.IsGuardrail,
	).Scan(&p.ID)
	return p, err
}

func (r *PGRepo) ListPermissions(ctx context.Context) ([]Permission, error) {
	rows, err := r.pool.Query(ctx,
		`select id, key, module, resource, action, coalesce(description,''), is_guardrail from authz.permissions order by key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Permission
	for rows.Next() {
		var p Permission
		if err := rows.Scan(&p.ID, &p.Key, &p.Module, &p.Resource, &p.Action, &p.Description, &p.IsGuardrail); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PGRepo) CreateRole(ctx context.Context, role Role) (Role, error) {
	err := r.withTenant(ctx, role.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into authz.roles (tenant_id, key, name, is_system) values ($1,$2,$3,false) returning id`,
			role.TenantID, role.Key, role.Name,
		).Scan(&role.ID)
	})
	if isUnique(err) {
		return Role{}, ErrConflict
	}
	return role, err
}

func (r *PGRepo) GetRole(ctx context.Context, tenantID, id string) (Role, error) {
	var role Role
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`select id, coalesce(tenant_id::text,''), key, name, is_system from authz.roles where id=$1`, id,
		).Scan(&role.ID, &role.TenantID, &role.Key, &role.Name, &role.IsSystem)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	return role, err
}

func (r *PGRepo) ListRoles(ctx context.Context, tenantID string) ([]Role, error) {
	var out []Role
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, coalesce(tenant_id::text,''), key, name, is_system from authz.roles
			 where tenant_id is null or tenant_id = $1 order by is_system desc, key`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var role Role
			if err := rows.Scan(&role.ID, &role.TenantID, &role.Key, &role.Name, &role.IsSystem); err != nil {
				return err
			}
			out = append(out, role)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) SetRolePermission(ctx context.Context, tenantID, roleID, permissionID, effect string) error {
	return r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`insert into authz.role_permissions (role_id, permission_id, effect) values ($1,$2,$3)
			 on conflict (role_id, permission_id) do update set effect=excluded.effect`,
			roleID, permissionID, effect)
		return err
	})
}

func (r *PGRepo) ListRolePermissions(ctx context.Context, tenantID, roleID string) ([]Permission, error) {
	var out []Permission
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select p.id, p.key, p.module, p.resource, p.action, coalesce(p.description,''), p.is_guardrail
			 from authz.role_permissions rp join authz.permissions p on p.id = rp.permission_id
			 where rp.role_id=$1`, roleID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p Permission
			if err := rows.Scan(&p.ID, &p.Key, &p.Module, &p.Resource, &p.Action, &p.Description, &p.IsGuardrail); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) CreateAssignment(ctx context.Context, a RoleAssignment) (RoleAssignment, error) {
	err := r.withTenant(ctx, a.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into authz.role_assignments (tenant_id, role_id, profile_id, scope, scope_ref, granted_by)
			 values ($1,$2,$3,$4,$5,$6) returning id, created_at`,
			a.TenantID, a.RoleID, a.ProfileID, a.Scope, nullable(a.ScopeRef), nullable(a.GrantedBy),
		).Scan(&a.ID, &a.CreatedAt)
	})
	return a, err
}

func (r *PGRepo) ListAssignments(ctx context.Context, tenantID, profileID string) ([]RoleAssignment, error) {
	var out []RoleAssignment
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, tenant_id::text, role_id::text, profile_id::text, scope, coalesce(scope_ref::text,''),
			        coalesce(granted_by::text,''), created_at
			 from authz.role_assignments where profile_id=$1`, profileID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a RoleAssignment
			if err := rows.Scan(&a.ID, &a.TenantID, &a.RoleID, &a.ProfileID, &a.Scope, &a.ScopeRef, &a.GrantedBy, &a.CreatedAt); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}

func (r *PGRepo) CreateGrant(ctx context.Context, g Grant) (Grant, error) {
	err := r.withTenant(ctx, g.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`insert into authz.grants (tenant_id, permission_id, profile_id, effect, scope, scope_ref, expires_at, granted_by)
			 values ($1,$2,$3,$4,$5,$6,$7,$8) returning id, created_at`,
			g.TenantID, g.PermissionID, g.ProfileID, g.Effect, g.Scope, nullable(g.ScopeRef), g.ExpiresAt, nullable(g.GrantedBy),
		).Scan(&g.ID, &g.CreatedAt)
	})
	return g, err
}

func (r *PGRepo) ListGrants(ctx context.Context, tenantID, profileID string) ([]Grant, error) {
	var out []Grant
	err := r.withTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`select id, tenant_id::text, permission_id::text, profile_id::text, effect, scope,
			        coalesce(scope_ref::text,''), expires_at, coalesce(granted_by::text,''), created_at
			 from authz.grants where profile_id=$1`, profileID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g Grant
			if err := rows.Scan(&g.ID, &g.TenantID, &g.PermissionID, &g.ProfileID, &g.Effect, &g.Scope, &g.ScopeRef, &g.ExpiresAt, &g.GrantedBy, &g.CreatedAt); err != nil {
				return err
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	return out, err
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