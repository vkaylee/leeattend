package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/ids"
)

// HashRefreshToken returns a one-way SHA-256 digest suitable for session storage.
func HashRefreshToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

// Inviolable Token Lifetimes per auth-permission-matrix.md Section 6.
const (
	AccessTokenDuration  = 15 * time.Minute
	RefreshTokenDuration = 7 * 24 * time.Hour
)

var (
	ErrInvalidToken   = errors.New("invalid token")
	ErrExpiredToken   = errors.New("token has expired")
	ErrInvalidSubject = errors.New("invalid token subject")
	ErrTokenRevoked   = errors.New("token has been revoked")
)

// Claims identifies an authenticated user and token lifetime.
// ponytail: HMAC-SHA256 is current symmetric token signing. Upgrade to RS256/EdDSA if public-key verification is needed without sharing a secret.
type Claims struct {
	AuthVersion *int64 `json:"auth_version"`
	jwt.RegisteredClaims
}

// GenerateToken creates an HMAC-SHA256 access token for the given user ID.
func GenerateToken(userID ids.UserID, secret string, duration time.Duration) (string, error) {
	if duration <= 0 {
		duration = AccessTokenDuration
	}
	now := time.Now().UTC()
	return GenerateTokenWithTimes(userID, secret, now, now.Add(duration))
}

// GenerateTokenWithTimes creates an HMAC-SHA256 access token with explicit issued-at and expiration timestamps.
func GenerateTokenWithTimes(userID ids.UserID, secret string, issuedAt, expiresAt time.Time) (string, error) {
	return GenerateVersionedTokenWithTimes(userID, secret, 0, issuedAt, expiresAt)
}

func GenerateVersionedTokenWithTimes(userID ids.UserID, secret string, version int64, issuedAt, expiresAt time.Time) (string, error) {
	claims := Claims{AuthVersion: &version, RegisteredClaims: jwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
	}}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", apperror.UnauthorizedArgs(apperror.KeyInvalidToken, map[string]string{
			"details": fmt.Sprintf("Token generation failed: %v", err),
		})
	}
	return signed, nil
}

// VerifyTokenClaims parses and validates an HMAC-SHA256 JWT, checking signature and expiration.
func VerifyTokenClaims(tokenStr string, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid || claims.AuthVersion == nil || *claims.AuthVersion < 0 {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// VerifyToken validates the token and returns the parsed user ID from the subject.
func VerifyToken(tokenStr string, secret string) (ids.UserID, error) {
	claims, err := VerifyTokenClaims(tokenStr, secret)
	if err != nil {
		return ids.UserID{}, err
	}
	userID, err := ids.ParseUserID(claims.Subject)
	if err != nil {
		return ids.UserID{}, ErrInvalidSubject
	}
	return userID, nil
}
