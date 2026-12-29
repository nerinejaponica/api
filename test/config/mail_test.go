package config_test

import (
	"testing"

	"github.com/nerinejaponica/api/internal/config"
)

func loadMail(t *testing.T, driver, key, from, cmsURL string) (config.Mail, error) {
	t.Helper()
	setValidEnv(t)
	t.Setenv("MAIL_DRIVER", driver)
	t.Setenv("RESEND_API_KEY", key)
	t.Setenv("MAIL_FROM", from)
	t.Setenv("CMS_URL", cmsURL)
	cfg, err := config.Load()
	return cfg.Mail, err
}

func TestLoad_MailIsOffWithoutDriver(t *testing.T) {
	got, err := loadMail(t, "", "key", "from@example.com", "https://cms.example.com")

	if err != nil || got.Driver != "" {
		t.Errorf("err = %v, mail = %+v, want mail off", err, got)
	}
}

func TestLoad_ConsoleMailHasDefaultCMSURL(t *testing.T) {
	got, err := loadMail(t, "console", "", "", "")

	if err != nil || got.CMSURL != "http://localhost:5173" {
		t.Errorf("err = %v, url = %q, want the local default", err, got.CMSURL)
	}
}

func TestLoad_ResendMailReadsAllSettings(t *testing.T) {
	got, err := loadMail(t, "resend", "key", "from@example.com", "https://cms.example.com")

	if err != nil || got.APIKey != "key" || got.From != "from@example.com" {
		t.Errorf("err = %v, mail = %+v, want the settings", err, got)
	}
}

func TestLoad_ResendMailNeedsEverySetting(t *testing.T) {
	if _, err := loadMail(t, "resend", "key", "", "https://cms.example.com"); err == nil {
		t.Error("err = nil, want an error when MAIL_FROM is empty")
	}
}

func TestLoad_RefusesUnknownMailDriver(t *testing.T) {
	if _, err := loadMail(t, "smtp", "", "", ""); err == nil {
		t.Error("err = nil, want an error for an unknown driver")
	}
}

func TestLoad_RefusesRelativeCMSURL(t *testing.T) {
	if _, err := loadMail(t, "console", "", "", "cms.example.com"); err == nil {
		t.Error("err = nil, want an error for a URL without scheme")
	}
}
