//go:build integration

package integration

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/testdb"
)

// TestDBLatency measures pgx-backed repository latency (p95) separately from
// in-memory authorization. Reports actual DB round-trip cost.
func TestDBLatency(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	repo := applications.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	tenantA := "10000000-0000-0000-0000-000000000001"
	a, err := repo.Create(ctx, applications.Application{TenantID: tenantA, Slug: "perf", Name: "Perf", ClientType: "web", RedirectURIs: []string{"https://p/cb"}, Scopes: []string{"openid"}})
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	ds := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		start := time.Now()
		if _, err := repo.Get(ctx, tenantA, a.ID); err != nil {
			t.Fatal(err)
		}
		ds = append(ds, time.Since(start))
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	p95 := ds[int(float64(len(ds))*0.95)]
	avg := time.Duration(0)
	for _, d := range ds {
		avg += d
	}
	avg /= time.Duration(len(ds))
	t.Logf("DB-backed applications.Get: avg=%v p95=%v (n=%d)", avg, p95, n)
}