package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nerinejaponica/api/internal/constant"
)

const (
	MinJWTSecretLength = 32
	DefaultJWTTTL      = 24 * time.Hour

	storageSettingCount = 5
)

type Config struct {
	DatabaseURL    string
	AllowedOrigins []string
	JWTSecret      string
	JWTTTL         time.Duration
	CookieSecure   bool
	Storage        Storage
}

// Storage HOLDS THE CLOUDFLARE R2 SETTINGS, ALL EMPTY MEANS UPLOADS ARE NOT SET UP
type Storage struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	PublicBaseURL   string
}

// Enabled REPORTS WHETHER R2 IS SET UP
func (s Storage) Enabled() bool {
	return s.AccountID != ""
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
	// READ OPTIONAL R2 SETTINGS
	storage, err := loadStorage()
	if err != nil {
		return Config{}, err
	}
	cfg.Storage = storage
	return cfg, nil
}

func loadStorage() (Storage, error) {
	// GET R2 SETTINGS FROM ENVIRONMENT
	storage := Storage{
		AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		Bucket:          os.Getenv("R2_BUCKET"),
		PublicBaseURL:   strings.TrimRight(os.Getenv("R2_PUBLIC_BASE_URL"), "/"),
	}
	// NONE SET MEANS UPLOADS ARE OFF, THE REST OF THE API STILL RUNS
	set := countNonEmpty(storage.AccountID, storage.AccessKeyID, storage.SecretAccessKey, storage.Bucket, storage.PublicBaseURL)
	if set == 0 {
		return Storage{}, nil
	}
	// PARTLY SET IS A MISTAKE, FAIL AT STARTUP INSTEAD OF AT THE FIRST UPLOAD
	if set < storageSettingCount {
		return Storage{}, errors.New(constant.MsgR2Incomplete)
	}
	// THE PUBLIC URL IS PREPENDED TO EVERY FILE KEY, SO IT MUST BE AN ABSOLUTE HTTP(S) URL
	base, err := url.Parse(storage.PublicBaseURL)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return Storage{}, errors.New(constant.MsgR2PublicBaseURLInvalid)
	}
	return storage, nil
}

func countNonEmpty(values ...string) int {
	// COUNT THE VALUES THAT ARE NOT EMPTY
	count := 0
	for _, value := range values {
		if value != "" {
			count++
		}
	}
	return count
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
