package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nerinejaponica/api/internal/config"
)

func writeEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadDotEnv_MissingFileIsNotAnError(t *testing.T) {
	if err := config.LoadDotEnv(filepath.Join(t.TempDir(), "nope.env")); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestLoadDotEnv_ReadsKeysQuotesAndExport(t *testing.T) {
	path := writeEnv(t, "# comment\n\nNJ_A=one\nexport NJ_B=\"two words\"\nNJ_C = 'three'\nno-equals-sign\n")

	err := config.LoadDotEnv(path)

	if err != nil || os.Getenv("NJ_A") != "one" || os.Getenv("NJ_B") != "two words" || os.Getenv("NJ_C") != "three" {
		t.Errorf("err = %v, A=%q B=%q C=%q, want one, two words, three", err, os.Getenv("NJ_A"), os.Getenv("NJ_B"), os.Getenv("NJ_C"))
	}
}

func TestLoadDotEnv_KeepsVariableAlreadySet(t *testing.T) {
	t.Setenv("NJ_KEEP", "system")
	path := writeEnv(t, "NJ_KEEP=file\n")

	if err := config.LoadDotEnv(path); err != nil || os.Getenv("NJ_KEEP") != "system" {
		t.Errorf("err = %v, NJ_KEEP = %q, want system", err, os.Getenv("NJ_KEEP"))
	}
}

func TestLoadDotEnv_UnreadablePathReturnsError(t *testing.T) {
	if err := config.LoadDotEnv(t.TempDir()); err == nil {
		t.Error("err = nil, want an error when the path is a directory")
	}
}
