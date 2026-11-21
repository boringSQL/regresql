package regresql

import (
	"path/filepath"
	"testing"

	"github.com/boringsql/queries"
)

func plannedQuery(t *testing.T, name, relPath string, metadata map[string]string) *PlannedQuery {
	t.Helper()
	q, err := queries.NewQuery(name, "", "select 1;", metadata)
	if err != nil {
		t.Fatal(err)
	}
	return &PlannedQuery{
		Query:   &Query{q},
		SQLPath: filepath.Join("/root", relPath),
		RelPath: relPath,
	}
}

func TestSelects(t *testing.T) {
	orders := plannedQuery(t, "default", "orders/get.sql", nil)
	ordersOld := plannedQuery(t, "default", "orders_old/get.sql", nil)
	queryName := plannedQuery(t, "album-by-artist", "albums.sql", nil)
	bracketed := plannedQuery(t, "default", "odd[a].sql", nil)
	noTest := plannedQuery(t, "default", "orders/get.sql", map[string]string{"regresql": "notest"})
	noBaseline := plannedQuery(t, "default", "orders/get.sql", map[string]string{"regresql": "nobaseline"})

	tests := []struct {
		name       string
		run        string
		paths      []string
		pq         *PlannedQuery
		skips      skips
		want       bool
		wantReason string
	}{
		{name: "run on file name", run: "get", pq: orders, want: true},
		{name: "run on query name", run: "album-", pq: queryName, want: true},
		{name: "run miss", run: "album-", pq: orders, want: false},
		{name: "invalid run literal", run: "[", pq: bracketed, want: true},
		{name: "invalid run miss", run: "[", pq: orders, want: false},

		{name: "path dir", paths: []string{"orders"}, pq: orders, want: true},
		{name: "path dir boundary", paths: []string{"orders"}, pq: ordersOld, want: false},
		{name: "path glob", paths: []string{"orders/*.sql"}, pq: orders, want: true},

		{name: "notest", pq: noTest, skips: skips{noTest: true}, want: false, wantReason: "notest"},
		{name: "notest not requested", pq: noTest, want: true},
		{
			name: "nobaseline", pq: noBaseline,
			skips: skips{noTest: true, noBaseline: true}, want: false, wantReason: "nobaseline",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, reason := newFilters(tt.run, tt.paths).selects(tt.pq, tt.skips)
			if ok != tt.want || reason != tt.wantReason {
				t.Fatalf("selects() = %v, %q; want %v, %q", ok, reason, tt.want, tt.wantReason)
			}
		})
	}
}
