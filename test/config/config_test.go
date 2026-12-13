package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nerinejaponica/api/internal/config"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("JWT_SECRET", strings.Repeat("s", config.MinJWTSecretLength))
	t.Setenv("JWT_TTL", "")
	t.Setenv("COOKIE_SECURE", "")
}

func TestLoad_AppliesDefaults(t *testing.T) {
	setValidEnv(t)

	cfg, err := config.Load()

	if err != nil || cfg.JWTTTL != 24*time.Hour || !cfg.CookieSecure {
		t.Errorf("err = %v, ttl = %v, secure = %v, want nil, 24h, true", err, cfg.JWTTTL, cfg.CookieSecure)
	}
}

func TestLoad_ReadsOptionalValues(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_TTL", "2h")
	t.Setenv("COOKIE_SECURE", "false")

	cfg, err := config.Load()

	if err != nil || cfg.JWTTTL != 2*time.Hour || cfg.CookieSecure {
		t.Errorf("err = %v, ttl = %v, secure = %v, want nil, 2h, false", err, cfg.JWTTTL, cfg.CookieSecure)
	}
}

func TestLoad_RequiresDatabaseURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "")

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error when DATABASE_URL is empty")
	}
}

func TestLoad_RejectsMissingJWTSecret(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_SECRET", "")

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error when JWT_SECRET is empty")
	}
}

func TestLoad_RejectsShortJWTSecret(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_SECRET", strings.Repeat("s", config.MinJWTSecretLength-1))

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error when JWT_SECRET is 31 characters")
	}
}

func TestLoad_RejectsInvalidTTL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_TTL", "soon")

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error for an unparsable JWT_TTL")
	}
}

func TestLoad_RejectsNonPositiveTTL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_TTL", "0s")

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error for a zero JWT_TTL")
	}
}

func TestLoad_RejectsInvalidCookieSecure(t *testing.T) {
	setValidEnv(t)
	t.Setenv("COOKIE_SECURE", "maybe")

	if _, err := config.Load(); err == nil {
		t.Error("err = nil, want an error for a non-boolean COOKIE_SECURE")
	}
}
