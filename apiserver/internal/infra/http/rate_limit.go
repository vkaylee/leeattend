package httpinfra

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
	"github.com/vkaylee/leeattend/apiserver/internal/auth"
)

type RateLimitConfig struct {
	MaxReadRequests  uint64
	MaxWriteRequests uint64
	WindowSecs       uint64
}

func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		MaxReadRequests:  120,
		MaxWriteRequests: 30,
		WindowSecs:       60,
	}
}

type RateLimiterBackend interface {
	CheckRateLimit(context.Context, string, uint64) (uint64, error)
}

// RateLimitMiddleware enforces method-based rate limiting and fails closed on backend failure.
func RateLimitMiddleware(cfg RateLimitConfig, jwtSecret string, backend RateLimiterBackend) Middleware {
	if cfg.MaxReadRequests == 0 {
		cfg.MaxReadRequests = 120
	}
	if cfg.MaxWriteRequests == 0 {
		cfg.MaxWriteRequests = 30
	}
	if cfg.WindowSecs == 0 {
		cfg.WindowSecs = 60
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.Pattern
			if path == "" {
				path = r.URL.Path
			}
			if strings.HasSuffix(path, "/health") || strings.HasSuffix(path, "/health/ready") {
				next.ServeHTTP(w, r)
				return
			}

			identity := resolveRateLimitIdentity(r, jwtSecret)
			tier := rateLimitTier(r.Method)
			limit := cfg.MaxWriteRequests
			if tier == "r" {
				limit = cfg.MaxReadRequests
			}
			key := "rate:" + identity + ":" + tier + ":" + path

			if backend == nil {
				apperror.WriteError(w, r, apperror.ServiceUnavailable(apperror.KeyServiceUnavailable))
				return
			}
			count, err := backend.CheckRateLimit(r.Context(), key, cfg.WindowSecs)
			if err != nil {
				apperror.WriteError(w, r, apperror.ServiceUnavailable(apperror.KeyServiceUnavailable))
				return
			}

			if count > limit {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", strconv.FormatUint(cfg.WindowSecs, 10))
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":"RATE_LIMITED","message":"Too many requests. Please try again later."}}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func rateLimitTier(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return "r"
	default:
		return "w"
	}
}

func resolveRateLimitIdentity(r *http.Request, jwtSecret string) string {
	if token := bearerToken(r); token != "" && jwtSecret != "" {
		if userID, err := auth.VerifyToken(token, jwtSecret); err == nil {
			return "u:" + userID.String()
		}
	}

	// Never trust caller-supplied forwarding headers (X-Forwarded-For, X-Real-IP, Forwarded) as rate-limit identity.
	if r.RemoteAddr != "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil && host != "" {
			return "ip:" + host
		}
		return "ip:" + r.RemoteAddr
	}
	return "ip:unknown"
}
