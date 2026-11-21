package regresql

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateWithoutSnapshotBlock(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "regresql"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "pguri: postgres://u@127.0.0.1:1/x?connect_timeout=1\n"
	if err := os.WriteFile(filepath.Join(root, "regresql", "regress.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "snapshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(GetSnapshotPath(nil, root), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if got := Migrate(MigrateOptions{Root: root}); got != 1 {
		t.Fatalf("Migrate() = %d, want 1", got)
	}
}
