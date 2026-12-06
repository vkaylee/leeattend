//go:build integration

package repository

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/identity"
	cryptoinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/crypto"
)

func testEmployeeWorkbook(t *testing.T, code string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	files := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" r:id="r1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="r1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   `<worksheet><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>full_name</t></is></c><c r="B1" t="inlineStr"><is><t>employee_id_number</t></is></c><c r="C1" t="inlineStr"><is><t>hire_date</t></is></c></row><row r="2"><c r="A2" t="inlineStr"><is><t>Test Person</t></is></c><c r="B2" t="inlineStr"><is><t>` + code + `</t></is></c><c r="C2" t="inlineStr"><is><t>2026-01-01</t></is></c></row></sheetData></worksheet>`,
	}
	for name, content := range files {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestIntegrationImportQueueRetryAndStaleLease(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	actor, id := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'integration-test-hash')`, actor, actor.String()+"@invalid.test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM infra_job_events WHERE job_id=$1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM infra_job_records WHERE id=$1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM outbox_jobs WHERE id=$1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM attendance_import_jobs WHERE id=$1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, actor)
	})
	crypto, err := cryptoinfra.NewService("test", map[string][]byte{"test": []byte("01234567890123456789012345678901")})
	if err != nil {
		t.Fatal(err)
	}
	hasher, err := identity.NewHasher("01234567890123456789012345678901")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, id.String())
	repo := EmployeeImportRepository{DB: pool}
	q := EmployeeImportQueue{Repo: repo, Crypto: crypto, StorageDir: dir}
	// Invalid workbook exercises failure and retry without storing plaintext.
	if err := q.EnqueueEmployeeImport(ctx, api.EmployeeImportJob{JobID: id, UserID: actor, FilePath: path, Content: []byte("sensitive-test-marker")}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == "sensitive-test-marker" {
		t.Fatal("plaintext persisted")
	}
	if err := q.enqueue(ctx, id, actor, path, "employee_import"); err == nil {
		t.Fatal("duplicate enqueue succeeded")
	}
	worker := NewEmployeeImportWorker(repo, hasher, crypto, 10, nil)
	if !worker.processOne(ctx) {
		t.Fatal("job not claimed")
	}
	var status string
	var attempt int
	if err := pool.QueryRow(ctx, `SELECT status,attempts FROM outbox_jobs WHERE id=$1`, id).Scan(&status, &attempt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempt != 1 {
		t.Fatalf("retry state=%s attempt=%d", status, attempt)
	}
	stale := uuid.New()
	if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET status='processing',lease_token=$2,locked_until=now()-interval '1 second' WHERE id=$1`, id, stale); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := lockImportLease(ctx, tx, id, stale); !errors.Is(err, ErrOutboxLeaseLost) {
		t.Fatalf("stale lease: %v", err)
	}
	_ = tx.Rollback(ctx)
	if !worker.processOne(ctx) {
		t.Fatal("restart did not reclaim job")
	}
	if err := pool.QueryRow(ctx, `SELECT status,attempts FROM outbox_jobs WHERE id=$1`, id).Scan(&status, &attempt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempt != 2 {
		t.Fatalf("reclaimed state=%s attempt=%d", status, attempt)
	}
	code := uuid.NewString()
	encrypted, err := crypto.Encrypt(string(testEmployeeWorkbook(t, code)))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(encrypted), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET available_at=now()-interval '1 second' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if !worker.processOne(ctx) {
		t.Fatal("retry not processed")
	}
	var processed int
	if err := pool.QueryRow(ctx, `SELECT status::text,processed_rows FROM attendance_import_jobs WHERE id=$1`, id).Scan(&status, &processed); err != nil {
		t.Fatal(err)
	}
	if status != "completed" || processed != 1 {
		t.Fatalf("completion=%s count=%d", status, processed)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM employee_tenures WHERE employee_number=$1`, code).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("employee count=%d", count)
	}
	if worker.processOne(ctx) {
		t.Fatal("completed job claimed again")
	}
	snapshot, err := (MonitorRepository{DB: pool}).GetQueueSnapshot(ctx, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, job := range snapshot.RecentJobs {
		if job.JobID == id {
			found = true
			if job.Status != "completed" || job.CompletedBatches != 1 {
				t.Fatalf("monitor status=%s count=%d", job.Status, job.CompletedBatches)
			}
		}
	}
	if !found {
		t.Fatal("completed job missing from monitor")
	}
	var employeeID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT employee_id FROM employee_tenures WHERE employee_number=$1`, code).Scan(&employeeID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM employee_tenures WHERE employee_id=$1`, employeeID)
		_, _ = pool.Exec(ctx, `DELETE FROM employee_profiles WHERE employee_id=$1`, employeeID)
		_, _ = pool.Exec(ctx, `DELETE FROM employees WHERE id=$1`, employeeID)
	})
}
