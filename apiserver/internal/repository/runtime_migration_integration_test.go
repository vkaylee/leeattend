//go:build integration

package repository

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestIntegrationRuntimeUpgradesPreserveExistingRowsAndRerun(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	schema := "upgrade_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = tx.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, `CREATE TABLE `+schema+`.users(id uuid PRIMARY KEY, full_name text); CREATE TABLE `+schema+`.schema_migrations(version text PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err = tx.Exec(ctx, `INSERT INTO `+schema+`.users VALUES ($1,'synthetic retained row')`, id); err != nil {
		t.Fatal(err)
	}
	for pass := 0; pass < 2; pass++ {
		for _, name := range []string{"20261205_postgres_security", "20261205_postgres_jobs"} {
			data, err := os.ReadFile("../../migrations/upgrades/" + name + ".sql")
			if err != nil {
				t.Fatal(err)
			}
			sql := strings.TrimSpace(string(data))
			sql = strings.TrimPrefix(sql, "BEGIN;")
			sql = strings.TrimSuffix(strings.TrimSpace(sql), "COMMIT;")
			sql = strings.ReplaceAll(sql, "public.", schema+".")
			sql = strings.ReplaceAll(sql, "table_schema = 'public'", "table_schema = '"+schema+"'")
			if _, err = tx.Exec(ctx, sql); err != nil {
				t.Fatalf("upgrade %s pass %d: %v", name, pass, err)
			}
		}
	}
	var count int
	var version int64
	if err = tx.QueryRow(ctx, `SELECT auth_version FROM `+schema+`.users WHERE id=$1 AND full_name='synthetic retained row'`, id).Scan(&version); err != nil || version != 0 {
		t.Fatalf("row/version lost: %d %v", version, err)
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+schema+`.schema_migrations`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("markers=%d err=%v", count, err)
	}
}
