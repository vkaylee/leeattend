//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

func TestSecurityStateConcurrentBucketAndLockout(t *testing.T) {
	pool, ctx := requireTenureIntegrationDatabase(t)
	state, err := NewSecurityState(pool, "test-secret-at-least-32-bytes-long")
	if err != nil {
		t.Fatal(err)
	}
	key := uuid.NewString()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM auth_rate_buckets WHERE bucket_hash=$1`, state.digest("rate", key))
		_, _ = pool.Exec(context.Background(), `DELETE FROM auth_login_lockouts WHERE identity_hash=$1`, state.digest("login", key))
	})
	const workers = 24
	counts := make(chan uint64, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := state.CheckRateLimit(ctx, key, 60)
			if err != nil {
				errs <- err
				return
			}
			counts <- n
		}()
	}
	wg.Wait()
	close(errs)
	close(counts)
	for err := range errs {
		t.Fatal(err)
	}
	seen := make(map[uint64]bool)
	for n := range counts {
		seen[n] = true
	}
	if len(seen) != workers || !seen[workers] {
		t.Fatalf("non-atomic counts: %v", seen)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth_rate_buckets SET expires_at = NOW() - interval '1 second' WHERE bucket_hash = $1`, state.digest("rate", key)); err != nil {
		t.Fatal(err)
	}
	if count, err := state.CheckRateLimit(ctx, key, 60); err != nil || count != 1 {
		t.Fatalf("expired bucket count=%d err=%v", count, err)
	}
	for i := 0; i < 5; i++ {
		if err := state.RecordFailure(ctx, key); err != nil {
			t.Fatal(err)
		}
	}
	locked, err := state.IsLocked(ctx, key)
	if err != nil || !locked {
		t.Fatalf("lockout=%v err=%v", locked, err)
	}
	var rawStored bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM auth_rate_buckets WHERE bucket_hash = convert_to($1, 'UTF8'))`, key).Scan(&rawStored); err != nil || rawStored {
		t.Fatalf("raw bucket persisted=%v err=%v", rawStored, err)
	}
	if err := state.ClearFailures(ctx, key); err != nil {
		t.Fatal(err)
	}
	locked, err = state.IsLocked(ctx, key)
	if err != nil || locked {
		t.Fatalf("lockout after clear=%v err=%v", locked, err)
	}
}

func TestSecurityConcurrentReset(t *testing.T) {
	pool, ctx := requireTenureIntegrationDatabase(t)
	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'old')`, userID, fmt.Sprintf("security-race-%s@example.invalid", userID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID) })
	repo := AuthRepository{DB: pool}
	token := uuid.NewString()
	if err := repo.CreateResetVerifier(ctx, token, userID, time.Minute); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- repo.ResetPasswordAtomic(ctx, token, "new") }()
	}
	var success, invalid int
	for i := 0; i < 2; i++ {
		err := <-results
		if err == nil {
			success++
		} else if errors.Is(err, service.ErrResetTokenInvalid) {
			invalid++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || invalid != 1 {
		t.Fatalf("success=%d invalid=%d", success, invalid)
	}
}

func TestSecurityResetRollbackAndVersion(t *testing.T) {
	pool, ctx := requireTenureIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	userID := uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'old')`, userID, fmt.Sprintf("security-%s@example.invalid", userID))
	if err != nil {
		t.Fatal(err)
	}
	repo := AuthRepository{DB: tx}
	token := uuid.NewString()
	if err := repo.CreateResetVerifier(ctx, token, userID, time.Minute); err != nil {
		t.Fatal(err)
	}
	// Savepoint rollback must preserve the verifier and the original password.
	err = repo.withAuthTx(ctx, func(ctx context.Context, inner pgx.Tx) error {
		if err := (AuthRepository{DB: inner}).ResetPasswordAtomic(ctx, token, "new"); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if err == nil {
		t.Fatal("expected rollback")
	}
	var password string
	var version int64
	if err := tx.QueryRow(ctx, `SELECT password_hash, auth_version FROM users WHERE id=$1`, userID).Scan(&password, &version); err != nil || password != "old" || version != 0 {
		t.Fatalf("rollback: %q %d %v", password, version, err)
	}
	if err := repo.ResetPasswordAtomic(ctx, token, "new"); err != nil {
		t.Fatal(err)
	}
	if err := repo.ResetPasswordAtomic(ctx, token, "new"); !errors.Is(err, service.ErrResetTokenInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	expired := uuid.NewString()
	if err := repo.CreateResetVerifier(ctx, expired, userID, -time.Second); err != nil {
		t.Fatal(err)
	}
	if err := repo.ResetPasswordAtomic(ctx, expired, "new"); !errors.Is(err, service.ErrResetTokenInvalid) {
		t.Fatalf("expired reset: %v", err)
	}
	if err := tx.QueryRow(ctx, `SELECT password_hash, auth_version FROM users WHERE id=$1`, userID).Scan(&password, &version); err != nil || password != "new" || version != 1 {
		t.Fatalf("reset: %q %d %v", password, version, err)
	}
	stale := service.UserRecord{ID: userID, PasswordHash: "new", AuthVersion: 0}
	_, err = repo.IssueSession(ctx, stale, service.SessionRecord{ID: uuid.New(), UserID: userID, TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)})
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("stale issuance: %v", err)
	}
}
