package repository

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SecurityState stores rate buckets and login lockouts in PostgreSQL.
type SecurityState struct {
	DB  DBTX
	key []byte
}

func NewSecurityState(db DBTX, secret string) (*SecurityState, error) {
	if db == nil || len([]byte(secret)) < 32 {
		return nil, errors.New("security state requires database and HMAC secret of at least 32 bytes")
	}
	return &SecurityState{DB: db, key: []byte(secret)}, nil
}

func (s *SecurityState) digest(domain, value string) []byte {
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(domain + "\x00" + value))
	return mac.Sum(nil)
}

func (s *SecurityState) CheckRateLimit(ctx context.Context, key string, windowSecs uint64) (uint64, error) {
	if windowSecs == 0 || windowSecs > 86400 {
		return 0, errors.New("invalid rate limit window")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var count int64
	err := s.DB.QueryRow(ctx, `INSERT INTO auth_rate_buckets (bucket_hash, request_count, expires_at)
		VALUES ($1, 1, statement_timestamp() + $2 * interval '1 second')
		ON CONFLICT (bucket_hash) DO UPDATE SET
		request_count = CASE WHEN auth_rate_buckets.expires_at <= statement_timestamp() THEN 1 ELSE auth_rate_buckets.request_count + 1 END,
		expires_at = CASE WHEN auth_rate_buckets.expires_at <= statement_timestamp() THEN statement_timestamp() + $2 * interval '1 second' ELSE auth_rate_buckets.expires_at END
		RETURNING request_count`, s.digest("rate", key), int64(windowSecs)).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("check rate limit: %w", err)
	}
	if count == 1 {
		if err := s.Cleanup(ctx); err != nil {
			return 0, err
		}
	}
	return uint64(count), nil
}

// Cleanup removes a bounded batch without interfering with live lockouts.
func (s *SecurityState) Cleanup(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	queries := []string{
		`DELETE FROM auth_rate_buckets WHERE expires_at <= statement_timestamp() AND bucket_hash IN (SELECT bucket_hash FROM auth_rate_buckets WHERE expires_at <= statement_timestamp() LIMIT 100 FOR UPDATE SKIP LOCKED)`,
		`DELETE FROM auth_login_lockouts WHERE attempts_expires_at <= statement_timestamp() AND (locked_until IS NULL OR locked_until <= statement_timestamp()) AND identity_hash IN (SELECT identity_hash FROM auth_login_lockouts WHERE attempts_expires_at <= statement_timestamp() AND (locked_until IS NULL OR locked_until <= statement_timestamp()) LIMIT 100 FOR UPDATE SKIP LOCKED)`,
		`DELETE FROM auth_reset_tokens WHERE verifier IN (SELECT verifier FROM auth_reset_tokens WHERE expires_at <= statement_timestamp() LIMIT 100 FOR UPDATE SKIP LOCKED)`,
	}
	for _, query := range queries {
		if _, err := s.DB.Exec(ctx, query); err != nil {
			return fmt.Errorf("cleanup security state: %w", err)
		}
	}
	return nil
}

func (s *SecurityState) IsLocked(ctx context.Context, email string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var locked bool
	err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth_login_lockouts WHERE identity_hash = $1 AND locked_until > statement_timestamp())`, s.digest("login", strings.ToLower(strings.TrimSpace(email)))).Scan(&locked)
	if err != nil {
		return false, fmt.Errorf("check login lockout: %w", err)
	}
	return locked, nil
}

func (s *SecurityState) RecordFailure(ctx context.Context, email string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := s.DB.Exec(ctx, `INSERT INTO auth_login_lockouts (identity_hash, attempts, attempts_expires_at)
		VALUES ($1, 1, statement_timestamp() + interval '15 minutes')
		ON CONFLICT (identity_hash) DO UPDATE SET
		attempts = CASE WHEN auth_login_lockouts.attempts_expires_at <= statement_timestamp() THEN 1 ELSE auth_login_lockouts.attempts + 1 END,
		attempts_expires_at = CASE WHEN auth_login_lockouts.attempts_expires_at <= statement_timestamp() THEN statement_timestamp() + interval '15 minutes' ELSE auth_login_lockouts.attempts_expires_at END,
		locked_until = CASE WHEN auth_login_lockouts.attempts_expires_at <= statement_timestamp() THEN NULL
		WHEN auth_login_lockouts.attempts + 1 >= 5 THEN statement_timestamp() + (900 * (1 << LEAST(auth_login_lockouts.attempts + 1 - 5, 6)::int)) * interval '1 second'
		ELSE auth_login_lockouts.locked_until END`, s.digest("login", strings.ToLower(strings.TrimSpace(email))))
	if err != nil {
		return fmt.Errorf("record login failure: %w", err)
	}
	return nil
}

func (s *SecurityState) ClearFailures(ctx context.Context, email string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := s.DB.Exec(ctx, `DELETE FROM auth_login_lockouts WHERE identity_hash = $1`, s.digest("login", strings.ToLower(strings.TrimSpace(email))))
	if err != nil {
		return fmt.Errorf("clear login failures: %w", err)
	}
	return nil
}
