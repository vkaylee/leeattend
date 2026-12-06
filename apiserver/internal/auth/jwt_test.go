package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/domain/ids"
)

const testSecret = "test-jwt-secret-with-minimum-entropy-32-chars!!"

func TestGenerateAndVerifyToken(t *testing.T) {
	userID := ids.UserID(uuid.New())

	tokenStr, err := GenerateToken(userID, testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := VerifyTokenClaims(tokenStr, testSecret)
	if err != nil {
		t.Fatalf("VerifyTokenClaims failed: %v", err)
	}

	if claims.Subject != userID.String() {
		t.Errorf("got subject %s, want %s", claims.Subject, userID.String())
	}

	parsedID, err := VerifyToken(tokenStr, testSecret)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}
	if parsedID != userID {
		t.Errorf("got parsed ID %s, want %s", parsedID, userID)
	}
}

func TestExpiredTokenRejection(t *testing.T) {
	userID := ids.UserID(uuid.New())
	now := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Minute)),
		},
	})
	tokenStr, err := token.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("failed to create expired token: %v", err)
	}

	_, err = VerifyTokenClaims(tokenStr, testSecret)
	if err == nil {
		t.Fatal("expected expired token error, got nil")
	}
	if !errors.Is(err, ErrExpiredToken) {
		t.Errorf("expected ErrExpiredToken, got: %v", err)
	}
}

func TestInvalidSignatureRejection(t *testing.T) {
	userID := ids.UserID(uuid.New())
	tokenStr, err := GenerateToken(userID, testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	// 1. Verify with different secret
	_, err = VerifyTokenClaims(tokenStr, "wrong-secret-key-that-does-not-match")
	if err == nil {
		t.Fatal("expected error with wrong secret, got nil")
	}
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expected ErrInvalidToken, got: %v", err)
	}

	// 2. Tampered token payload
	parts := strings.Split(tokenStr, ".")
	if len(parts) == 3 {
		tampered := parts[0] + ".e30." + parts[2]
		_, err = VerifyTokenClaims(tampered, testSecret)
		if !errors.Is(err, ErrInvalidToken) {
			t.Errorf("expected ErrInvalidToken for tampered token, got: %v", err)
		}
	}
}

func TestMissingAuthVersionRejected(t *testing.T) {
	claims := jwt.RegisteredClaims{Subject: uuid.NewString(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyTokenClaims(token, testSecret); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("got %v, want invalid token", err)
	}
}

func TestInvalidSubjectRejection(t *testing.T) {
	version := int64(0)
	claims := Claims{
		AuthVersion: &version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "not-a-valid-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString([]byte(testSecret))

	_, err := VerifyToken(tokenStr, testSecret)
	if !errors.Is(err, ErrInvalidSubject) {
		t.Errorf("expected ErrInvalidSubject, got: %v", err)
	}
}
