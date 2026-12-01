//go:build integration

package integration

import (
	"context"
	"sort"
	"testing"
	"time"

	authz "github.com/g-zenr/SSO/internal/authorization"
	"github.com/g-zenr/SSO/internal/testdb"
)

// TestFullAuthzDBLatency measures the FULL database-backed authorization path:
// principal resolution (grants from DB) + OPA evaluation. Reports p50/p95/p99.
func TestFullAuthzDBLatency(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	rtPool := pool(t, runtimeURL)
	ctx := context.Background()
	ta := "10000000-0000-0000-0000-000000000001"

	// Seed a permission + grant + assignment as admin.
	ap := pool(t, adminURL)
	_, err := ap.Exec(ctx, `insert into authz.permissions (key,module,resource,action) values ('doc.read','docs','doc','read') on conflict do nothing`)
	if err != nil {
		t.Fatal(err)
	}
	var permID string
	_ = ap.QueryRow(ctx, `select id from authz.permissions where key='doc.read'`).Scan(&permID)
	_, _ = ap.Exec(ctx, `insert into authz.grants (tenant_id,permission_id,profile_id,effect,scope) values ($1,$2,'00000000-0000-0000-0000-000000000001','allow','TENANT')`, ta, permID)

	engine, err := authz.NewOPAEngine()
	if err != nil {
		t.Fatal(err)
	}

	// Resolver: query active grants from DB (tenant-scoped).
	resolve := func() []any {
		tx, _ := rtPool.Begin(ctx)
		defer tx.Rollback(ctx)
		_, _ = tx.Exec(ctx, "select set_config('app.tenant_id',$1,true)", ta)
		rows, _ := tx.Query(ctx, `select key, effect, scope from authz.grants g join authz.permissions p on p.id=g.permission_id where g.profile_id=$1 and (g.expires_at is null or g.expires_at>now())`, "00000000-0000-0000-0000-000000000001")
		defer rows.Close()
		var grants []any
		for rows.Next() {
			var k, e, s string
			_ = rows.Scan(&k, &e, &s)
			grants = append(grants, map[string]any{"permission_key": k, "effect": e, "scope": s})
		}
		_ = tx.Commit(ctx)
		return grants
	}

	const n = 100
	ds := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		start := time.Now()
		grants := resolve()
		_, _ = engine.Evaluate(ctx, authz.Request{
			TenantID: ta, SubjectID: "00000000-0000-0000-0000-000000000001",
			Action: "doc.read", Resource: "doc", ResourceID: "d1",
			Attributes: map[string]any{"grants": grants}, Now: time.Now(),
		})
		ds = append(ds, time.Since(start))
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	p := func(q float64) time.Duration { return ds[int(float64(len(ds))*q)] }
	t.Logf("FULL DB-backed authz (resolve+OPA): p50=%v p95=%v p99=%v (n=%d)", p(0.50), p(0.95), p(0.99), n)
}