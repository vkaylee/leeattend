//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

func TestExpiredRevokedRefreshCannotRevokeCurrentSessions(t *testing.T) {
	pool, ctx := requireTenureIntegrationDatabase(t)
	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'hash')`, userID, fmt.Sprintf("auth-expired-%s@example.invalid", userID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID) })
	repo := AuthRepository{DB: pool}
	oldToken := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO sessions (id,user_id,token,expires_at,revoked_at) VALUES ($1,$2,$3,now()-interval '1 hour',now()-interval '2 hours')`, uuid.New(), userID, oldToken); err != nil {
		t.Fatal(err)
	}
	current := service.SessionRecord{ID: uuid.New(), UserID: userID, TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)}
	if err := repo.CreateSession(ctx, current); err != nil {
		t.Fatal(err)
	}
	_, err := repo.RotateSession(ctx, oldToken, service.SessionRecord{ID: uuid.New(), TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)})
	if !errors.Is(err, service.ErrSessionNotFound) {
		t.Fatalf("expired refresh result=%v", err)
	}
	version, err := repo.AuthVersion(ctx, userID)
	if err != nil || version != 0 {
		t.Fatalf("current auth version=%d err=%v", version, err)
	}
	session, err := repo.FindSessionByTokenHash(ctx, current.TokenHash)
	if err != nil || session.RevokedAt != nil {
		t.Fatalf("current session unexpectedly revoked: err=%v", err)
	}
}

func TestAuthIssuanceAndRefreshWaitForRevocation(t *testing.T) {
	pool, ctx := requireTenureIntegrationDatabase(t)
	userID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'hash')`, userID, fmt.Sprintf("auth-race-%s@example.invalid", userID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID) })
	repo := AuthRepository{DB: pool}
	verified, err := repo.FindUserByID(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	old := service.SessionRecord{ID: uuid.New(), UserID: userID, TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)}
	if _, err := repo.IssueSession(ctx, verified, old); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := revokeUserSessionsDBTX(ctx, tx, userID); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{}, 2)
	results := make(chan error, 2)
	go func() {
		started <- struct{}{}
		_, err := repo.IssueSession(ctx, verified, service.SessionRecord{ID: uuid.New(), UserID: userID, TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)})
		results <- err
	}()
	go func() {
		started <- struct{}{}
		_, err := repo.RotateSession(ctx, old.TokenHash, service.SessionRecord{ID: uuid.New(), TokenHash: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)})
		results <- err
	}()
	<-started
	<-started
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		err := <-results
		if !errors.Is(err, service.ErrInvalidCredentials) && !errors.Is(err, service.ErrRefreshReuse) {
			t.Fatalf("unexpected race result: %v", err)
		}
	}
	var active int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id=$1 AND revoked_at IS NULL`, userID).Scan(&active); err != nil || active != 0 {
		t.Fatalf("active sessions=%d err=%v", active, err)
	}
}
