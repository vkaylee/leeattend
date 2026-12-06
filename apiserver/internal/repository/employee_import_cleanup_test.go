package repository

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestCompletedReplayCleanupIsScoped(t *testing.T) {
	for _, outside := range []bool{false, true} {
		t.Run(map[bool]string{false: "completed", true: "outside_directory"}[outside], func(t *testing.T) { checkReplayCleanup(t, outside) })
	}
}

func checkReplayCleanup(t *testing.T, outside bool) {
	t.Helper()
	dir := t.TempDir()
	imports := filepath.Join(dir, "imports")
	if err := os.Mkdir(imports, 0700); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	path := filepath.Join(imports, id.String()+".json")
	if outside {
		path = filepath.Join(dir, id.String()+".json")
	}
	writeReplayFixture(t, path)
	orphan := filepath.Join(imports, "unreferenced.json")
	writeReplayFixture(t, orphan)
	updated := false
	db := &fakeDBTX{
		queryFn: func(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
			if !strings.Contains(sql, "interval '24 hours'") || !strings.Contains(sql, "j.status='completed'") || !strings.Contains(sql, "LIMIT 100") {
				t.Fatal("unsafe retention query")
			}
			return &rbacTestRows{rows: [][]any{{id, path}}}, nil
		},
		execFn: func(context.Context, string, ...any) (pgconn.CommandTag, error) {
			updated = true
			return pgconn.NewCommandTag("UPDATE 1"), nil
		},
	}
	err := CleanupCompletedImportReplays(context.Background(), db, dir)
	assertReplayCleanupResult(t, path, outside, updated, err)
	assertReplayExists(t, orphan)
}

func assertReplayCleanupResult(t *testing.T, path string, outside, updated bool, err error) {
	t.Helper()
	if outside {
		if err == nil || updated {
			t.Fatal("outside path accepted")
		}
		assertReplayExists(t, path)
	} else {
		if err != nil || !updated {
			t.Fatalf("cleanup err=%v updated=%v", err, updated)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("completed fixture not removed")
		}
	}
}

func writeReplayFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("encrypted-fixture"), 0600); err != nil {
		t.Fatal(err)
	}
}
func assertReplayExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatal("file outside cleanup scope removed")
	}
}
