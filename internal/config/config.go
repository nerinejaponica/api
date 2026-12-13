package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nerinejaponica/api/internal/constant"
)

const (
	MinJWTSecretLength = 32
	DefaultJWTTTL      = 24 * time.Hour
)

type Config struct {
	DatabaseURL    string
	AllowedOrigins []string
	JWTSecret      string
	JWTTTL         time.Duration
	CookieSecure   bool
}

func Load() (Config, error) {
	// GET CONFIGURATION FROM ENVIRONMENT
	cfg := Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		AllowedOrigins: splitList(os.Getenv("CORS_ALLOWED_ORIGINS")),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTTTL:         DefaultJWTTTL,
		CookieSecure:   true,
	}
	// WHEN REQUIRED CONFIGURATION IS EMPTY
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New(constant.MsgDatabaseURLRequired)
	}
	// WHEN JWT SECRET IS TOO SHORT
	if len(cfg.JWTSecret) < MinJWTSecretLength {
		return Config{}, fmt.Errorf(constant.MsgJWTSecretRequired, MinJWTSecretLength)
	}
	// READ OPTIONAL TOKEN LIFETIME
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil || ttl <= 0 {
			return Config{}, errors.New(constant.MsgJWTTTLInvalid)
		}
		cfg.JWTTTL = ttl
	}
	// READ OPTIONAL SECURE COOKIE FLAG
	if raw := os.Getenv("COOKIE_SECURE"); raw != "" {
		secure, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, errors.New(constant.MsgCookieSecureInvalid)
		}
		cfg.CookieSecure = secure
	}
	return cfg, nil
}

func splitList(raw string) []string {
	// SPLIT COMMA SEPARATED VALUE AND DROP EMPTY ITEMS
	var out []string
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
