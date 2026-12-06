package repository

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (w *EmployeeImportWorker) cleanupCompleted(ctx context.Context) {
	if w.StorageDir == "" || time.Now().Before(w.nextCleanup) {
		return
	}
	w.nextCleanup = time.Now().Add(time.Hour)
	if err := CleanupCompletedImportReplays(ctx, w.repo.DB, w.StorageDir); err != nil {
		slog.Warn("completed import replay cleanup deferred")
	}
}

type completedReplay struct {
	id   uuid.UUID
	path string
}

// CleanupCompletedImportReplays removes completed replay files after the approved 24-hour retention.
// Orphaned, failed and dead-letter files require operator reconciliation and are never removed here.
func CleanupCompletedImportReplays(ctx context.Context, db DBTX, storageDir string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if db == nil || storageDir == "" {
		return errors.New("import cleanup configuration unavailable")
	}
	candidates, err := completedReplayCandidates(ctx, db)
	if err != nil || len(candidates) == 0 {
		return err
	}
	rootPath, err := filepath.Abs(filepath.Join(storageDir, "imports"))
	if err != nil {
		return errors.New("resolve import cleanup directory failed")
	}
	root, err := os.OpenRoot(rootPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.New("open import cleanup directory failed")
	}
	defer root.Close()
	for _, c := range candidates {
		if err := cleanupCompletedReplay(ctx, db, root, rootPath, c); err != nil {
			return err
		}
	}
	return nil
}

func cleanupCompletedReplay(ctx context.Context, db DBTX, root *os.Root, rootPath string, c completedReplay) error {
	if err := removeCompletedReplay(root, rootPath, c); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `UPDATE attendance_import_jobs SET file_path=NULL WHERE id=$1 AND status='completed' AND file_path=$2`, c.id, c.path); err != nil {
		return errors.New("record completed replay cleanup failed")
	}
	return nil
}

func completedReplayCandidates(ctx context.Context, db DBTX) ([]completedReplay, error) {
	rows, err := db.Query(ctx, `SELECT j.id,j.file_path FROM attendance_import_jobs j JOIN infra_job_records r ON r.id=j.id
		WHERE j.status='completed' AND j.target_type IN ('employee_import','bulk_termination')
		AND r.state='completed' AND r.finished_at <= clock_timestamp()-interval '24 hours' AND j.file_path IS NOT NULL
		ORDER BY r.finished_at,j.id LIMIT 100`)
	if err != nil {
		return nil, errors.New("read completed import cleanup candidates failed")
	}
	defer rows.Close()
	var candidates []completedReplay
	for rows.Next() {
		var c completedReplay
		if err := rows.Scan(&c.id, &c.path); err != nil {
			return nil, errors.New("read import cleanup candidate failed")
		}
		candidates = append(candidates, c)
	}
	if rows.Err() != nil {
		return nil, errors.New("read import cleanup candidates failed")
	}
	return candidates, nil
}

func approvedReplayName(rel string, id uuid.UUID) bool {
	return filepath.Base(rel) == rel && (strings.HasPrefix(rel, id.String()+"_") || rel == id.String()+".json" || rel == id.String()+".xlsx")
}

func removeCompletedReplay(root *os.Root, rootPath string, c completedReplay) error {
	path, err := filepath.Abs(c.path)
	if err != nil {
		return errors.New("invalid replay path")
	}
	rel, err := filepath.Rel(rootPath, path)
	if err != nil || !approvedReplayName(rel, c.id) {
		return errors.New("replay path outside approved cleanup scope")
	}
	info, err := root.Lstat(rel)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.New("inspect completed replay failed")
	}
	if !info.Mode().IsRegular() {
		return errors.New("replay cleanup requires regular file")
	}
	if err := root.Remove(rel); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("remove completed replay failed")
	}
	return nil
}
