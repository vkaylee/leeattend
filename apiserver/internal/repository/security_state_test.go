package repository

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSecurityStateFirstBucketRunsBoundedCleanup(t *testing.T) {
	deletes := 0
	db := &fakeDBTX{
		queryRowFn: func(context.Context, string, ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error { *(dest[0].(*int64)) = 1; return nil }}
		},
		execFn: func(_ context.Context, query string, _ ...any) (pgconn.CommandTag, error) {
			if !strings.Contains(query, "LIMIT 100 FOR UPDATE SKIP LOCKED") {
				t.Fatal("unbounded or blocking cleanup")
			}
			deletes++
			return pgconn.NewCommandTag("DELETE 0"), nil
		},
	}
	state, err := NewSecurityState(db, "test-secret-at-least-32-bytes-long")
	if err != nil {
		t.Fatal(err)
	}
	count, err := state.CheckRateLimit(context.Background(), "test", 60)
	if err != nil || count != 1 || deletes != 3 {
		t.Fatalf("count=%d deletes=%d error=%v", count, deletes, err)
	}
}

func TestSecurityStateHMACAndDatabaseFailure(t *testing.T) {
	db := &fakeDBTX{queryRowFn: func(context.Context, string, ...any) pgx.Row {
		return fakeRow{scanFn: func(...any) error { return errors.New("database unavailable") }}
	}}
	if _, err := NewSecurityState(db, "short"); err == nil {
		t.Fatal("short secret accepted")
	}
	state, err := NewSecurityState(db, "test-secret-at-least-32-bytes-long")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(state.digest("rate", "x"), state.digest("login", "x")) {
		t.Fatal("domain separation missing")
	}
	if _, err := state.CheckRateLimit(context.Background(), "x", 60); err == nil {
		t.Fatal("rate limit failed open")
	}
	if _, err := state.IsLocked(context.Background(), "x"); err == nil {
		t.Fatal("lockout failed open")
	}
}
