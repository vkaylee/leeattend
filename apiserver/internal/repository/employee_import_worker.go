package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/identity"
	cryptoinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/crypto"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

// EmployeeImportQueue stores only job IDs in the outbox. Files require a persistent
// single-node volume; shared durable storage is required before scaling replicas.
type EmployeeImportQueue struct {
	Repo       EmployeeImportRepository
	StorageDir string
	Crypto     *cryptoinfra.Service
}

func (q EmployeeImportQueue) EnqueueEmployeeImport(ctx context.Context, job api.EmployeeImportJob) error {
	if err := q.writeEncrypted(job.FilePath, job.Content); err != nil {
		return err
	}
	if err := q.enqueue(ctx, job.JobID, job.UserID, job.FilePath, "employee_import"); err != nil {
		q.cleanupUncommitted(job.JobID, job.FilePath)
		return err
	}
	return nil
}

func (q EmployeeImportQueue) EnqueueTerminationImport(ctx context.Context, job api.TerminationImportJob) error {
	dir := q.StorageDir
	if dir == "" {
		dir = "storage"
	}
	dir = filepath.Join(dir, "imports")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(job.Rows)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, job.JobID.String()+".json")
	if err := q.writeEncrypted(path, data); err != nil {
		return err
	}
	if err = q.enqueue(ctx, job.JobID, job.UserID, path, "bulk_termination"); err != nil {
		q.cleanupUncommitted(job.JobID, path)
		return err
	}
	return nil
}

func (q EmployeeImportQueue) cleanupUncommitted(id uuid.UUID, path string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	db, err := requireDB(q.Repo.DB, "employee import queue")
	if err != nil {
		return
	}
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM attendance_import_jobs WHERE id=$1)`, id).Scan(&exists); err == nil && !exists {
		_ = os.Remove(path)
	}
}

func (q EmployeeImportQueue) writeEncrypted(path string, data []byte) error {
	if q.Crypto == nil {
		return errors.New("import encryption unavailable")
	}
	ciphertext, err := q.Crypto.Encrypt(string(data))
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(ciphertext)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

func (q EmployeeImportQueue) enqueue(ctx context.Context, id, user uuid.UUID, path, kind string) error {
	if id == uuid.Nil || user == uuid.Nil || path == "" {
		return errors.New("invalid import job")
	}
	beginner, err := q.Repo.begin(ctx)
	if err != nil {
		return err
	}
	return service.WithTx(ctx, beginner, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO attendance_import_jobs (id,user_id,status,file_path,target_type) VALUES ($1,$2,'pending',$3,$4)`, id, user, path, kind); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_jobs (id,job_type,payload,status,dedupe_key) VALUES ($1,$2,'{}'::jsonb,'pending',$3)`, id, kind, "import:"+id.String()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO infra_job_records (id,task_type,priority,state,queued_at) VALUES ($1,$2,'normal','queued',now())`, id, kind); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO infra_job_events (id,job_id,event_type,to_state) VALUES (gen_random_uuid(),$1,'queued','queued')`, id)
		return err
	})
}

type EmployeeImportWorker struct {
	repo        EmployeeImportRepository
	hasher      identity.Hasher
	heartbeat   service.WorkerHeartbeatWriter
	crypto      *cryptoinfra.Service
	chunkSize   int
	StorageDir  string
	nextCleanup time.Time
	id          uuid.UUID
	stop        chan struct{}
	done        chan struct{}
	start       sync.Once
	close       sync.Once
}

func NewEmployeeImportWorker(repo EmployeeImportRepository, hasher identity.Hasher, crypto *cryptoinfra.Service, chunkSize int, heartbeat service.WorkerHeartbeatWriter) *EmployeeImportWorker {
	if chunkSize <= 0 {
		chunkSize = 100
	}
	return &EmployeeImportWorker{repo: repo, hasher: hasher, crypto: crypto, chunkSize: chunkSize, heartbeat: heartbeat, id: uuid.New(), stop: make(chan struct{}), done: make(chan struct{})}
}
func (w *EmployeeImportWorker) Start(ctx context.Context) { w.start.Do(func() { go w.run(ctx) }) }
func (w *EmployeeImportWorker) Shutdown(ctx context.Context) error {
	w.close.Do(func() { close(w.stop) })
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (w *EmployeeImportWorker) run(parent context.Context) {
	defer close(w.done)
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	go func() {
		select {
		case <-w.stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	defer w.deleteHeartbeat()
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		w.cleanupCompleted(ctx)
		w.writeHeartbeat(ctx, "IDLE", nil)
		for ctx.Err() == nil && w.processOne(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
func (w *EmployeeImportWorker) deleteHeartbeat() {
	if w.heartbeat == nil {
		return
	}
	cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := w.heartbeat.DeleteWorkerHeartbeat(cleanup, w.id); err != nil {
		slog.Warn("import heartbeat delete failed", "worker_id", w.id)
	}
}

func (w *EmployeeImportWorker) writeHeartbeat(ctx context.Context, status string, kind *string) {
	if w.heartbeat == nil {
		return
	}
	hbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := w.heartbeat.WriteWorkerHeartbeat(hbCtx, w.id, status, kind, time.Now().UTC()); err != nil {
		slog.Warn("import heartbeat write failed", "worker_id", w.id)
	}
}

func (w *EmployeeImportWorker) processOne(ctx context.Context) bool {
	beginner, err := w.repo.begin(ctx)
	if err != nil {
		return false
	}
	id, lease, kind, path, attempt, err := claimImportJob(ctx, beginner)
	if err != nil || id == uuid.Nil {
		return false
	}
	w.writeHeartbeat(ctx, "PROCESSING", &kind)
	workCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-workCtx.Done():
				return
			case <-ticker.C:
				w.writeHeartbeat(workCtx, "PROCESSING", &kind)
			}
		}
	}()
	defer func() { cancel(); <-hbDone }()
	ctx = workCtx
	err = w.replayImport(ctx, id, lease, kind, path)
	if err != nil {
		failCtx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		if failErr := failImportJob(failCtx, beginner, id, lease, attempt); failErr != nil {
			slog.Warn("import job failure transition failed", "job_id", id, "attempt", attempt, "sqlstate", importSQLState(failErr))
		}
		stop()
	}
	return ctx.Err() == nil
}

func claimImportJob(ctx context.Context, beginner TxBeginner) (uuid.UUID, uuid.UUID, string, string, int, error) {
	var id, lease uuid.UUID
	var kind, path string
	var attempt int
	err := service.WithTx(ctx, beginner, func(ctx context.Context, tx pgx.Tx) error {
		if err := expireImportJobs(ctx, tx); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT o.id,o.job_type,j.file_path,o.attempts FROM outbox_jobs o JOIN attendance_import_jobs j ON j.id=o.id WHERE o.job_type IN ('employee_import','bulk_termination') AND o.attempts < 5 AND ((o.status='pending' AND o.available_at<=now()) OR (o.status='processing' AND o.locked_until<=now())) ORDER BY o.available_at,o.id LIMIT 1 FOR UPDATE OF o SKIP LOCKED`).Scan(&id, &kind, &path, &attempt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		lease = uuid.New()
		attempt++
		if _, err = tx.Exec(ctx, `UPDATE outbox_jobs SET status='processing',lease_token=$2,locked_until=now()+interval '5 minutes',attempts=$3,updated_at=now() WHERE id=$1`, id, lease, attempt); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE attendance_import_jobs SET status='processing' WHERE id=$1`, id); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE infra_job_records SET state='processing',attempt_count=$2,lease_token=$3,lease_expires_at=now()+interval '5 minutes',started_at=COALESCE(started_at,now()),updated_at=now() WHERE id=$1`, id, attempt, lease); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO infra_job_events (id,job_id,event_type,from_state,to_state,attempt_count,lease_token) VALUES (gen_random_uuid(),$1,'processing','queued','processing',$2,$3)`, id, attempt, lease)
		return err
	})
	return id, lease, kind, path, attempt, err
}

func (w *EmployeeImportWorker) replayImport(ctx context.Context, id, lease uuid.UUID, kind, path string) error {
	data, err := os.ReadFile(path)
	if err == nil {
		if w.crypto == nil {
			err = errors.New("import encryption unavailable")
		} else {
			var plaintext string
			plaintext, err = w.crypto.Decrypt(string(data))
			data = []byte(plaintext)
		}
	}
	if err == nil {
		if kind == "bulk_termination" {
			var rows []api.TerminationJobRow
			err = json.Unmarshal(data, &rows)
			if err == nil && len(rows) == 0 {
				err = errors.New("empty termination import")
			}
			if err == nil {
				_, err = w.repo.terminateEmployments(ctx, rows, id, lease)
			}
		} else {
			err = w.importEmployees(ctx, id, lease, data)
		}
	}
	return err
}

func expireImportJobs(ctx context.Context, tx pgx.Tx) error {
	rows, err := tx.Query(ctx, `UPDATE outbox_jobs SET status='dead_letter',dead_letter_at=now(),lease_token=NULL,locked_until=NULL,updated_at=now(),last_error='IMPORT_LEASE_EXPIRED' WHERE job_type IN ('employee_import','bulk_termination') AND status='processing' AND attempts>=5 AND locked_until<=now() RETURNING id,attempts`)
	if err != nil {
		return err
	}
	type expiredJob struct {
		id       uuid.UUID
		attempts int
	}
	var expired []expiredJob
	for rows.Next() {
		var job expiredJob
		if err := rows.Scan(&job.id, &job.attempts); err != nil {
			rows.Close()
			return err
		}
		expired = append(expired, job)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, job := range expired {
		if _, err := tx.Exec(ctx, `UPDATE attendance_import_jobs SET status='failed',error_log='IMPORT_LEASE_EXPIRED' WHERE id=$1`, job.id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE infra_job_records SET state='dead_letter',error_code='IMPORT_LEASE_EXPIRED',lease_token=NULL,lease_expires_at=NULL,finished_at=now(),updated_at=now() WHERE id=$1`, job.id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO infra_job_events (id,job_id,event_type,from_state,to_state,attempt_count,reason_code) VALUES (gen_random_uuid(),$1,'dead_letter','processing','dead_letter',$2,'IMPORT_LEASE_EXPIRED')`, job.id, job.attempts); err != nil {
			return err
		}
	}
	return nil
}

func lockImportLease(ctx context.Context, tx pgx.Tx, id, lease uuid.UUID) error {
	var exists bool
	err := tx.QueryRow(ctx, `SELECT true FROM outbox_jobs WHERE id=$1 AND status='processing' AND lease_token=$2 AND locked_until>clock_timestamp() FOR UPDATE`, id, lease).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOutboxLeaseLost
	}
	return err
}
func finishImportJob(ctx context.Context, tx pgx.Tx, id, lease uuid.UUID, count int) error {
	if _, err := tx.Exec(ctx, `UPDATE attendance_import_jobs SET status='completed',total_rows=$2,processed_rows=$2,error_log=NULL,updated_at=clock_timestamp() WHERE id=$1`, id, count); err != nil {
		return err
	}
	result, err := tx.Exec(ctx, `UPDATE outbox_jobs SET status='completed',last_error=NULL,lease_token=NULL,locked_until=NULL,updated_at=now() WHERE id=$1 AND lease_token=$2 AND status='processing' AND locked_until>clock_timestamp()`, id, lease)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return ErrOutboxLeaseLost
	}
	if _, err = tx.Exec(ctx, `UPDATE infra_job_records SET state='completed',finished_at=now(),error_code=NULL,error_summary=NULL,next_attempt_at=NULL,lease_token=NULL,lease_expires_at=NULL,updated_at=now() WHERE id=$1`, id); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO infra_job_events (id,job_id,event_type,from_state,to_state) VALUES (gen_random_uuid(),$1,'completed','processing','completed')`, id)
	return err
}
func importSQLState(err error) string {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || len(pgErr.Code) != 5 {
		return ""
	}
	for _, c := range pgErr.Code {
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return ""
		}
	}
	return pgErr.Code
}

func failImportJob(ctx context.Context, beginner TxBeginner, id, lease uuid.UUID, attempt int) error {
	return service.WithTx(ctx, beginner, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockImportLease(ctx, tx, id, lease); err != nil {
			return err
		}
		state := "retryable"
		outbox := "pending"
		jobStatus := "pending"
		if attempt >= 5 {
			state = "dead_letter"
			outbox = "dead_letter"
			jobStatus = "failed"
		}
		result, err := tx.Exec(ctx, `UPDATE outbox_jobs SET status=$3::text,lease_token=NULL,locked_until=NULL,available_at=now()+interval '1 minute',last_error='IMPORT_PROCESSING_FAILED',dead_letter_at=CASE WHEN $3::text='dead_letter' THEN now() ELSE NULL END,updated_at=now() WHERE id=$1 AND lease_token=$2 AND locked_until>clock_timestamp()`, id, lease, outbox)
		if err != nil {
			return err
		}
		if result.RowsAffected() != 1 {
			return ErrOutboxLeaseLost
		}
		if _, err := tx.Exec(ctx, `UPDATE attendance_import_jobs SET status=$2::import_job_status_type,error_log='IMPORT_PROCESSING_FAILED' WHERE id=$1`, id, jobStatus); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE infra_job_records SET state=$2,error_code='IMPORT_PROCESSING_FAILED',lease_token=NULL,lease_expires_at=NULL,updated_at=now() WHERE id=$1`, id, state); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO infra_job_events (id,job_id,event_type,from_state,to_state,attempt_count,reason_code) VALUES (gen_random_uuid(),$1,$2::text,'processing',$2::text,$3,'IMPORT_PROCESSING_FAILED')`, id, state, attempt)
		return err
	})
}

func (w *EmployeeImportWorker) importEmployees(ctx context.Context, id, lease uuid.UUID, data []byte) error {
	requests, err := w.prepareImportEmployees(data)
	if err != nil {
		return err
	}
	beginner, err := w.repo.begin(ctx)
	if err != nil {
		return err
	}
	for {
		done := false
		err = service.WithTx(ctx, beginner, func(ctx context.Context, tx pgx.Tx) error {
			return w.importEmployeeChunk(ctx, tx, id, lease, requests, &done)
		})
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}
func (w *EmployeeImportWorker) importEmployeeChunk(ctx context.Context, tx pgx.Tx, id, lease uuid.UUID, requests []api.CreateEmployeeRequest, done *bool) error {
	if err := lockImportLease(ctx, tx, id, lease); err != nil {
		return err
	}
	var processed int
	if err := tx.QueryRow(ctx, `SELECT processed_rows FROM attendance_import_jobs WHERE id=$1 FOR UPDATE`, id).Scan(&processed); err != nil {
		return err
	}
	if processed < 0 || processed > len(requests) {
		return errors.New("invalid import checkpoint")
	}
	end := processed + w.chunkSize
	if end > len(requests) {
		end = len(requests)
	}
	if err := insertImportEmployees(ctx, tx, requests[processed:end]); err != nil {
		return err
	}
	if end == len(requests) {
		*done = true
		return finishImportJob(ctx, tx, id, lease, end)
	}
	if _, err := tx.Exec(ctx, `UPDATE attendance_import_jobs SET total_rows=$2,processed_rows=$3 WHERE id=$1`, id, len(requests), end); err != nil {
		return err
	}
	return renewImportLease(ctx, tx, id, lease)
}

func renewImportLease(ctx context.Context, tx pgx.Tx, id, lease uuid.UUID) error {
	result, err := tx.Exec(ctx, `UPDATE outbox_jobs SET locked_until=clock_timestamp()+interval '5 minutes',updated_at=clock_timestamp() WHERE id=$1 AND lease_token=$2 AND locked_until>clock_timestamp()`, id, lease)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return ErrOutboxLeaseLost
	}
	_, err = tx.Exec(ctx, `UPDATE infra_job_records SET lease_expires_at=clock_timestamp()+interval '5 minutes',updated_at=clock_timestamp() WHERE id=$1 AND lease_token=$2`, id, lease)
	return err
}

func insertImportEmployees(ctx context.Context, tx pgx.Tx, requests []api.CreateEmployeeRequest) error {
	for _, req := range requests {
		if err := lockAndVerifyNewEmployeeUniqueness(ctx, tx, req); err != nil {
			return err
		}
		if err := validateEmploymentScopeRefs(ctx, tx, req.EmployerID, req.DepartmentID, req.PrimaryLocationID); err != nil {
			return err
		}
		if _, err := insertNewEmployeeGraph(ctx, tx, req); err != nil {
			return err
		}
	}
	return nil
}

func (w *EmployeeImportWorker) prepareImportEmployees(data []byte) ([]api.CreateEmployeeRequest, error) {
	rows, err := api.ParseEmployeeImportWorkbook(data)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("empty employee import")
	}
	requests := make([]api.CreateEmployeeRequest, 0, len(rows))
	for _, row := range rows {
		req := api.CreateEmployeeRequest{FullName: row["full_name"], EmployeeIDNumber: row["employee_id_number"], HireDate: row["hire_date"], Phone: optionalImportValue(row["phone"]), DateOfBirth: optionalImportValue(row["date_of_birth"]), NationalID: optionalImportValue(row["national_id"]), Tags: []string{}}
		for key, target := range map[string]**uuid.UUID{"employer_id": &req.EmployerID, "department_id": &req.DepartmentID, "primary_location_id": &req.PrimaryLocationID} {
			if value := strings.TrimSpace(row[key]); value != "" {
				parsed, e := uuid.Parse(value)
				if e != nil || parsed == uuid.Nil {
					return nil, errors.New("invalid import reference")
				}
				*target = &parsed
			}
		}
		req, err = api.PrepareEmployeeImport(req, w.hasher)
		if err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, nil
}

func optionalImportValue(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}
