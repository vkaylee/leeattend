package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/auth"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/ids"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountLocked      = errors.New("account is temporarily locked")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionRevoked     = errors.New("session is revoked")
	ErrRefreshReuse       = errors.New("refresh token reuse detected")
	ErrEmailExists        = errors.New("email already exists")
	ErrFullNameRequired   = errors.New("full name is required")
	ErrInvalidEmail       = errors.New("invalid email format")
	ErrPasswordTooShort   = errors.New("password too short")
	ErrPasswordTooLong    = errors.New("password too long")
	ErrPasswordComplexity = errors.New("password complexity")
	ErrResetTokenInvalid  = errors.New("reset token invalid")
	ErrCurrentPassword    = errors.New("current password is incorrect")
)

type UserRecord struct {
	ID                uuid.UUID
	Email             string
	PasswordHash      string
	FullName          *string
	AvatarURL         *string
	Bio               *string
	PreferredLanguage *string
	CreatedAt         time.Time
	AvatarFileID      *uuid.UUID
	AuthVersion       int64
}

type UpdateUserProfileRequest struct {
	FullName          *string `json:"full_name"`
	AvatarURL         *string `json:"avatar_url"`
	Bio               *string `json:"bio"`
	PreferredLanguage *string `json:"preferred_language"`
}

type SessionRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type AuthRepository interface {
	FindUserByEmail(context.Context, string) (UserRecord, error)
	FindUserByID(context.Context, uuid.UUID) (UserRecord, error)
	UpdateUserProfile(context.Context, uuid.UUID, UpdateUserProfileRequest) (UserRecord, error)
	ListOrganizationUsers(context.Context) ([]UserRecord, error)
	CreateUserWithAdminCheck(context.Context, UserRecord) (bool, error)
	UpdatePasswordHash(context.Context, uuid.UUID, string) error
	CreateSession(context.Context, SessionRecord) error
	FindSessionByTokenHash(context.Context, string) (SessionRecord, error)
	RevokeSession(context.Context, uuid.UUID, time.Time) error
	RevokeAllSessions(context.Context, uuid.UUID, time.Time) error
}

type AtomicAuthRepository interface {
	IssueSession(context.Context, UserRecord, SessionRecord) (UserRecord, error)
	RotateSession(context.Context, string, SessionRecord) (UserRecord, error)
	ChangePasswordAtomic(context.Context, uuid.UUID, string, string) error
	CreateResetVerifier(context.Context, string, uuid.UUID, time.Duration) error
	ResetPasswordAtomic(context.Context, string, string) error
}

type LoginLimiter interface {
	IsLocked(context.Context, string) (bool, error)
	RecordFailure(context.Context, string) error
	ClearFailures(context.Context, string) error
}

type AuthService struct {
	Repository AuthRepository
	Limiter    LoginLimiter
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type AuthResponse struct {
	AccessToken  string
	RefreshToken string
	User         UserRecord
}

func (s AuthService) Login(ctx context.Context, email, password string) (AuthResponse, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" || s.Repository == nil {
		return AuthResponse{}, ErrInvalidCredentials
	}
	if s.Limiter == nil {
		return AuthResponse{}, errors.New("login limiter unavailable")
	}
	locked, err := s.Limiter.IsLocked(ctx, email)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("check login lockout: %w", err)
	}
	if locked {
		return AuthResponse{}, ErrAccountLocked
	}
	user, err := s.Repository.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			if err := s.Limiter.RecordFailure(ctx, email); err != nil {
				return AuthResponse{}, fmt.Errorf("record login failure: %w", err)
			}
			return AuthResponse{}, ErrInvalidCredentials
		}
		return AuthResponse{}, fmt.Errorf("find user: %w", err)
	}
	valid, _ := auth.VerifyPassword(password, user.PasswordHash)
	if !valid {
		if err := s.Limiter.RecordFailure(ctx, email); err != nil {
			return AuthResponse{}, fmt.Errorf("record login failure: %w", err)
		}
		return AuthResponse{}, ErrInvalidCredentials
	}
	if err := s.Limiter.ClearFailures(ctx, email); err != nil {
		return AuthResponse{}, fmt.Errorf("clear login failures: %w", err)
	}
	return s.issueSession(ctx, user)
}

func (s AuthService) Refresh(ctx context.Context, refreshToken string) (AuthResponse, error) {
	if refreshToken == "" || s.Repository == nil {
		return AuthResponse{}, ErrSessionNotFound
	}
	repo, ok := s.Repository.(AtomicAuthRepository)
	if !ok {
		return AuthResponse{}, errors.New("atomic auth repository unavailable")
	}
	newToken, err := randomRefreshToken()
	if err != nil {
		return AuthResponse{}, err
	}
	ttl := s.RefreshTTL
	if ttl <= 0 {
		ttl = auth.RefreshTokenDuration
	}
	session := SessionRecord{ID: uuid.New(), TokenHash: hashRefreshToken(newToken), ExpiresAt: time.Now().UTC().Add(ttl)}
	user, err := repo.RotateSession(ctx, hashRefreshToken(refreshToken), session)
	if err != nil {
		return AuthResponse{}, err
	}
	return s.signSession(user, newToken)
}

func (s AuthService) issueSession(ctx context.Context, user UserRecord) (AuthResponse, error) {
	repo, ok := s.Repository.(AtomicAuthRepository)
	if !ok {
		return AuthResponse{}, errors.New("atomic auth repository unavailable")
	}
	refreshTTL := s.RefreshTTL
	if refreshTTL <= 0 {
		refreshTTL = auth.RefreshTokenDuration
	}
	refreshToken, err := randomRefreshToken()
	if err != nil {
		return AuthResponse{}, fmt.Errorf("generate refresh token: %w", err)
	}
	session := SessionRecord{ID: uuid.New(), UserID: user.ID, TokenHash: hashRefreshToken(refreshToken), ExpiresAt: time.Now().UTC().Add(refreshTTL)}
	user, err = repo.IssueSession(ctx, user, session)
	if err != nil {
		return AuthResponse{}, err
	}
	return s.signSession(user, refreshToken)
}

func (s AuthService) signSession(user UserRecord, refreshToken string) (AuthResponse, error) {
	ttl := s.AccessTTL
	if ttl <= 0 {
		ttl = auth.AccessTokenDuration
	}
	now := time.Now().UTC()
	accessToken, err := auth.GenerateVersionedTokenWithTimes(ids.UserID(user.ID), s.JWTSecret, user.AuthVersion, now, now.Add(ttl))
	if err != nil {
		return AuthResponse{}, fmt.Errorf("generate access token: %w", err)
	}
	return AuthResponse{AccessToken: accessToken, RefreshToken: refreshToken, User: user}, nil
}

func randomRefreshToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
func hashRefreshToken(value string) string { return auth.HashRefreshToken(value) }

func (s AuthService) Register(ctx context.Context, email, password, fullName string) (AuthResponse, error) {
	if strings.TrimSpace(fullName) == "" {
		return AuthResponse{}, ErrFullNameRequired
	}
	if err := ValidateEmail(email); err != nil {
		return AuthResponse{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return AuthResponse{}, err
	}
	if s.Repository == nil {
		return AuthResponse{}, errors.New("auth service: nil repository")
	}
	existing, err := s.Repository.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err == nil && existing.ID != uuid.Nil {
		return AuthResponse{}, ErrEmailExists
	}
	if err != nil && !errors.Is(err, ErrInvalidCredentials) {
		return AuthResponse{}, fmt.Errorf("find user: %w", err)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("hash password: %w", err)
	}
	fn := strings.TrimSpace(fullName)
	user := UserRecord{
		ID:           uuid.New(),
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: hash,
		FullName:     &fn,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := s.Repository.CreateUserWithAdminCheck(ctx, user); err != nil {
		if errors.Is(err, ErrEmailExists) {
			return AuthResponse{}, ErrEmailExists
		}
		return AuthResponse{}, fmt.Errorf("create user: %w", err)
	}
	return s.issueSession(ctx, user)
}

func (s AuthService) ForgotPassword(ctx context.Context, email string) error {
	trimmed := strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(trimmed, "@") || trimmed == "" || s.Repository == nil {
		return nil
	}
	user, err := s.Repository.FindUserByEmail(ctx, trimmed)
	if errors.Is(err, ErrInvalidCredentials) || (err == nil && user.ID == uuid.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	repo, ok := s.Repository.(AtomicAuthRepository)
	if !ok {
		return errors.New("atomic auth repository unavailable")
	}
	token, err := randomRefreshToken()
	if err != nil {
		return err
	}
	return repo.CreateResetVerifier(ctx, token, user.ID, 15*time.Minute)
}

func (s AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if strings.TrimSpace(token) == "" || s.Repository == nil {
		return ErrResetTokenInvalid
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	repo, ok := s.Repository.(AtomicAuthRepository)
	if !ok {
		return errors.New("atomic auth repository unavailable")
	}
	newHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	return repo.ResetPasswordAtomic(ctx, strings.TrimSpace(token), newHash)
}

func (s AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	if s.Repository == nil {
		return errors.New("auth service: nil repository")
	}
	user, err := s.Repository.FindUserByID(ctx, userID)
	if errors.Is(err, ErrInvalidCredentials) || (err == nil && user.ID != userID) {
		return ErrSessionNotFound
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	valid, _ := auth.VerifyPassword(oldPassword, user.PasswordHash)
	if !valid {
		return ErrCurrentPassword
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	newHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	repo, ok := s.Repository.(AtomicAuthRepository)
	if !ok {
		return errors.New("atomic auth repository unavailable")
	}
	return repo.ChangePasswordAtomic(ctx, userID, user.PasswordHash, newHash)
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooShort
	}
	if len(password) > 128 {
		return ErrPasswordTooLong
	}
	hasDigitOrPunct := false
	for _, r := range password {
		if (r >= '0' && r <= '9') || (r >= 33 && r <= 47) || (r >= 58 && r <= 64) || (r >= 91 && r <= 96) || (r >= 123 && r <= 126) {
			hasDigitOrPunct = true
			break
		}
	}
	if !hasDigitOrPunct {
		return ErrPasswordComplexity
	}
	return nil
}

func ValidateEmail(email string) error {
	trimmed := strings.TrimSpace(email)
	if len(trimmed) == 0 || len(trimmed) > 254 {
		return ErrInvalidEmail
	}
	parts := strings.Split(trimmed, "@")
	if len(parts) != 2 {
		return ErrInvalidEmail
	}
	local, domain := parts[0], parts[1]
	if len(local) == 0 || len(local) > 64 {
		return ErrInvalidEmail
	}
	if len(domain) == 0 || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return ErrInvalidEmail
	}
	return nil
}
func (s AuthService) Profile(ctx context.Context, userID uuid.UUID) (UserRecord, error) {
	if s.Repository == nil {
		return UserRecord{}, errors.New("auth service: nil repository")
	}
	user, err := s.Repository.FindUserByID(ctx, userID)
	if err != nil {
		return UserRecord{}, err
	}
	if user.ID != userID {
		return UserRecord{}, ErrSessionNotFound
	}
	return user, nil
}

func (s AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateUserProfileRequest) (UserRecord, error) {
	if s.Repository == nil {
		return UserRecord{}, errors.New("auth service: nil repository")
	}
	return s.Repository.UpdateUserProfile(ctx, userID, req)
}

func (s AuthService) OrganizationUsers(ctx context.Context) ([]UserRecord, error) {
	if s.Repository == nil {
		return nil, errors.New("auth service: nil repository")
	}
	return s.Repository.ListOrganizationUsers(ctx)
}
