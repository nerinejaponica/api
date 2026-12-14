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
	for _, name := range []string{"R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET", "R2_PUBLIC_BASE_URL"} {
		t.Setenv(name, "")
	}
}

func setValidStorageEnv(t *testing.T) {
	t.Helper()
	t.Setenv("R2_ACCOUNT_ID", "account")
	t.Setenv("R2_ACCESS_KEY_ID", "key-id")
	t.Setenv("R2_SECRET_ACCESS_KEY", strings.Repeat("k", 40))
	t.Setenv("R2_BUCKET", "bucket")
	t.Setenv("R2_PUBLIC_BASE_URL", "https://cdn.example.com")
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

func TestLoad_LeavesStorageOffWhenUnset(t *testing.T) {
	setValidEnv(t)

	cfg, err := config.Load()

	if err != nil || cfg.Storage.Enabled() {
		t.Errorf("err = %v, enabled = %v, want nil, false", err, cfg.Storage.Enabled())
	}
}

func TestLoad_ReadsStorage(t *testing.T) {
	setValidEnv(t)
	setValidStorageEnv(t)

	cfg, err := config.Load()

	if err != nil || !cfg.Storage.Enabled() || cfg.Storage.Bucket != "bucket" || cfg.Storage.AccountID != "account" {
		t.Errorf("err = %v, storage = %+v, want nil and the R2 values", err, cfg.Storage)
	}
}

func TestLoad_TrimsTrailingSlashFromPublicBaseURL(t *testing.T) {
	setValidEnv(t)
	setValidStorageEnv(t)
	t.Setenv("R2_PUBLIC_BASE_URL", "https://cdn.example.com//")

	cfg, err := config.Load()

	if err != nil || cfg.Storage.PublicBaseURL != "https://cdn.example.com" {
		t.Errorf("err = %v, url = %q, want nil, %q", err, cfg.Storage.PublicBaseURL, "https://cdn.example.com")
	}
}

func TestLoad_RejectsPartialStorage(t *testing.T) {
	for _, missing := range []string{"R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET", "R2_PUBLIC_BASE_URL"} {
		setValidEnv(t)
		setValidStorageEnv(t)
		t.Setenv(missing, "")

		if _, err := config.Load(); err == nil {
			t.Errorf("err = nil, want an error when only %s is empty", missing)
		}
	}
}

func TestLoad_RejectsInvalidPublicBaseURL(t *testing.T) {
	for _, raw := range []string{"cdn.example.com", "ftp://cdn.example.com", "https://", "://bad"} {
		setValidEnv(t)
		setValidStorageEnv(t)
		t.Setenv("R2_PUBLIC_BASE_URL", raw)

		if _, err := config.Load(); err == nil {
			t.Errorf("err = nil, want an error for R2_PUBLIC_BASE_URL %q", raw)
		}
	}
}
