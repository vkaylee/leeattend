//go:build integration

package repository

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/identity"
	cryptoinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/crypto"
)

type importRecoveryFixture struct {
	pool   *pgxpool.Pool
	ctx    context.Context
	id     uuid.UUID
	actor  uuid.UUID
	repo   EmployeeImportRepository
	worker *EmployeeImportWorker
}

func newImportRecoveryFixture(t *testing.T, content []byte) importRecoveryFixture {
	t.Helper()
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
	repo := EmployeeImportRepository{DB: pool}
	queue := EmployeeImportQueue{Repo: repo, Crypto: crypto, StorageDir: dir}
	if err := queue.EnqueueEmployeeImport(ctx, api.EmployeeImportJob{JobID: id, UserID: actor, FilePath: filepath.Join(dir, id.String()), Content: content}); err != nil {
		t.Fatal(err)
	}
	return importRecoveryFixture{pool: pool, ctx: ctx, id: id, actor: actor, repo: repo, worker: NewEmployeeImportWorker(repo, hasher, crypto, 2, nil)}
}

func recoveryWorkbook(t *testing.T, codes []string) []byte {
	t.Helper()
	original := testEmployeeWorkbook(t, codes[0])
	reader, err := zip.NewReader(bytes.NewReader(original), int64(len(original)))
	if err != nil {
		t.Fatal(err)
	}
	var result bytes.Buffer
	writer := zip.NewWriter(&result)
	for _, file := range reader.File {
		copyRecoveryWorkbookFile(t, writer, file, codes)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return result.Bytes()
}

func copyRecoveryWorkbookFile(t *testing.T, writer *zip.Writer, file *zip.File, codes []string) {
	src, err := file.Open()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(src)
	_ = src.Close()
	if err != nil {
		t.Fatal(err)
	}
	if file.Name == "xl/worksheets/sheet1.xml" {
		var rows strings.Builder
		for i, code := range codes[1:] {
			n := i + 3
			fmt.Fprintf(&rows, `<row r="%d"><c r="A%d" t="inlineStr"><is><t>Test Person</t></is></c><c r="B%d" t="inlineStr"><is><t>%s</t></is></c><c r="C%d" t="inlineStr"><is><t>2026-01-01</t></is></c></row>`, n, n, n, code, n)
		}
		data = []byte(strings.Replace(string(data), "</sheetData>", rows.String()+"</sheetData>", 1))
	}
	dst, err := writer.Create(file.Name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dst.Write(data); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationEmployeeImportResumesCommittedChunks(t *testing.T) {
	codes := make([]string, 5)
	for i := range codes {
		codes[i] = uuid.NewString()
	}
	workbook := recoveryWorkbook(t, codes)
	f := newImportRecoveryFixture(t, workbook)
	t.Cleanup(func() { cleanupRecoveryEmployees(t, f, codes) })
	id, lease, _, _, attempt, err := claimImportJob(f.ctx, f.pool)
	if err != nil || id != f.id {
		t.Fatalf("claim: id=%s err=%v", id, err)
	}
	commitRecoveryChunks(t, f, workbook, id, lease)
	assertRecoveryStatus(t, f, "processing", 4)
	if err := failImportJob(f.ctx, f.pool, id, lease, attempt); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(f.ctx, `UPDATE outbox_jobs SET available_at=now()-interval '1 second' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if !f.worker.processOne(f.ctx) {
		t.Fatal("retry not processed")
	}
	assertRecoveryStatus(t, f, "completed", len(codes))
	assertRecoveryUnique(t, f, codes)
}

func cleanupRecoveryEmployees(t *testing.T, f importRecoveryFixture, codes []string) {
	rows, err := f.pool.Query(f.ctx, `SELECT employee_id FROM employee_tenures WHERE employee_number=ANY($1)`, codes)
	if err != nil {
		t.Errorf("cleanup lookup: %v", err)
		return
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			t.Errorf("cleanup scan: %v", err)
			return
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		t.Errorf("cleanup rows: %v", err)
		return
	}
	for _, query := range []string{`DELETE FROM employee_tenures WHERE employee_id=ANY($1)`, `DELETE FROM employee_profiles WHERE employee_id=ANY($1)`, `DELETE FROM employees WHERE id=ANY($1)`} {
		if _, err := f.pool.Exec(f.ctx, query, ids); err != nil {
			t.Errorf("cleanup employees: %v", err)
		}
	}
}

func commitRecoveryChunks(t *testing.T, f importRecoveryFixture, workbook []byte, id, lease uuid.UUID) {
	t.Helper()
	requests, err := f.worker.prepareImportEmployees(workbook)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		tx, err := f.pool.Begin(f.ctx)
		if err != nil {
			t.Fatal(err)
		}
		done := false
		if err := f.worker.importEmployeeChunk(f.ctx, tx, id, lease, requests, &done); err != nil {
			_ = tx.Rollback(f.ctx)
			t.Fatal(err)
		}
		if done {
			_ = tx.Rollback(f.ctx)
			t.Fatal("import completed before checkpoint")
		}
		if err := tx.Commit(f.ctx); err != nil {
			t.Fatal(err)
		}
	}
}

func assertRecoveryStatus(t *testing.T, f importRecoveryFixture, wantStatus string, wantCount int) {
	t.Helper()
	status, count, err := f.repo.GetEmployeeImportStatus(f.ctx, f.id, f.actor)
	if err != nil || status != wantStatus || count != wantCount {
		t.Fatalf("status=%s count=%d err=%v", status, count, err)
	}
}

func assertRecoveryUnique(t *testing.T, f importRecoveryFixture, codes []string) {
	t.Helper()
	var rows, distinct int
	if err := f.pool.QueryRow(f.ctx, `SELECT count(*),count(DISTINCT employee_number) FROM employee_tenures WHERE employee_number=ANY($1)`, codes).Scan(&rows, &distinct); err != nil {
		t.Fatal(err)
	}
	if rows != len(codes) || distinct != len(codes) {
		t.Fatalf("employee rows=%d distinct=%d", rows, distinct)
	}
}

func TestIntegrationEmployeeImportExhaustedAttempts(t *testing.T) {
	f := newImportRecoveryFixture(t, []byte("invalid workbook"))
	for attempt := 1; attempt <= 5; attempt++ {
		if _, err := f.pool.Exec(f.ctx, `UPDATE outbox_jobs SET available_at=now()-interval '1 second' WHERE id=$1`, f.id); err != nil {
			t.Fatal(err)
		}
		if !f.worker.processOne(f.ctx) {
			t.Fatalf("attempt %d not processed", attempt)
		}
	}
	assertRecoveryDeadLetter(t, f)
	if f.worker.processOne(f.ctx) {
		t.Fatal("dead-letter job reclaimed")
	}
}

func assertRecoveryDeadLetter(t *testing.T, f importRecoveryFixture) {
	t.Helper()
	var outbox, job, record string
	var attempts int
	var deadLettered bool
	if err := f.pool.QueryRow(f.ctx, `SELECT o.status,o.attempts,o.dead_letter_at IS NOT NULL,j.status::text,r.state FROM outbox_jobs o JOIN attendance_import_jobs j ON j.id=o.id JOIN infra_job_records r ON r.id=o.id WHERE o.id=$1`, f.id).Scan(&outbox, &attempts, &deadLettered, &job, &record); err != nil {
		t.Fatal(err)
	}
	if outbox != "dead_letter" || attempts != 5 || !deadLettered || job != "failed" || record != "dead_letter" {
		t.Fatalf("outbox=%s attempts=%d dead_lettered=%t job=%s record=%s", outbox, attempts, deadLettered, job, record)
	}
}

func TestIntegrationEmployeeImportStatusActorScope(t *testing.T) {
	f := newImportRecoveryFixture(t, []byte("invalid workbook"))
	if _, err := f.pool.Exec(f.ctx, `UPDATE attendance_import_jobs SET processed_rows=3,total_rows=5 WHERE id=$1`, f.id); err != nil {
		t.Fatal(err)
	}
	status, count, err := f.repo.GetEmployeeImportStatus(f.ctx, f.id, f.actor)
	if err != nil || status != "pending" || count != 3 {
		t.Fatalf("owner status=%s count=%d err=%v", status, count, err)
	}
	status, count, err = f.repo.GetEmployeeImportStatus(f.ctx, f.id, uuid.New())
	if !errors.Is(err, api.ErrNotFound) || status != "" || count != 0 {
		t.Fatalf("other actor status=%s count=%d err=%v", status, count, err)
	}
}
