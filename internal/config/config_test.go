package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/usecases/wms/cells"
)

func TestEnsureJwtSecretGeneratesAndPersists(t *testing.T) {
	baseDir := t.TempDir()
	cfg := &Config{}
	cfg.Auth.Mode = AuthModeLocal
	cfg.Storage.BaseDir = baseDir

	if err := cfg.EnsureJwtSecret(); err != nil {
		t.Fatalf("ensure jwt secret: %v", err)
	}
	if cfg.Auth.JwtSecret == "" {
		t.Fatal("expected generated jwt secret")
	}

	secretPath := filepath.Join(baseDir, jwtSecretFileName)
	info, err := os.Stat(secretPath)
	if err != nil {
		t.Fatalf("stat jwt secret: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected jwt secret permissions 0600, got %o", perm)
	}

	first := cfg.Auth.JwtSecret

	next := &Config{}
	next.Auth.Mode = AuthModeLocal
	next.Storage.BaseDir = baseDir
	if err := next.EnsureJwtSecret(); err != nil {
		t.Fatalf("ensure jwt secret on next start: %v", err)
	}
	if next.Auth.JwtSecret != first {
		t.Fatal("expected persisted jwt secret to be reused")
	}
}

func TestEnsureJwtSecretKeepsExplicitValue(t *testing.T) {
	baseDir := t.TempDir()
	cfg := &Config{}
	cfg.Auth.Mode = AuthModeLocal
	cfg.Auth.JwtSecret = "explicit-secret"
	cfg.Storage.BaseDir = baseDir

	if err := cfg.EnsureJwtSecret(); err != nil {
		t.Fatalf("ensure jwt secret: %v", err)
	}
	if cfg.Auth.JwtSecret != "explicit-secret" {
		t.Fatalf("expected explicit secret to be preserved, got %q", cfg.Auth.JwtSecret)
	}
	if _, err := os.Stat(filepath.Join(baseDir, jwtSecretFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected no secret file for explicit value, stat err: %v", err)
	}
}

func TestEnsureJwtSecretSkipsWhenAuthDisabled(t *testing.T) {
	baseDir := t.TempDir()
	cfg := &Config{}
	cfg.Auth.Mode = AuthModeNone
	cfg.Storage.BaseDir = baseDir

	if err := cfg.EnsureJwtSecret(); err != nil {
		t.Fatalf("ensure jwt secret: %v", err)
	}
	if cfg.Auth.JwtSecret != "" {
		t.Fatalf("expected empty secret with disabled auth, got %q", cfg.Auth.JwtSecret)
	}
	if _, err := os.Stat(filepath.Join(baseDir, jwtSecretFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected no secret file with disabled auth, stat err: %v", err)
	}
}

func setRequiredDBEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USERNAME", "test")
	t.Setenv("DB_PASSWORD", "test")
	t.Setenv("DB_NAME", "test")
}

func TestNewConfigDefaultCellNameTemplate(t *testing.T) {
	setRequiredDBEnv(t)

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if cfg.CellNameTemplate != cells.DefaultTemplate {
		t.Fatalf("expected default template %q, got %q", cells.DefaultTemplate, cfg.CellNameTemplate)
	}
}

func TestNewConfigRejectsInvalidCellNameTemplate(t *testing.T) {
	setRequiredDBEnv(t)
	t.Setenv("WHS_CELL_NAME_TEMPLATE", "{zone:02}\n{number:02}")

	if _, err := NewConfig(); err == nil {
		t.Fatal("expected error for invalid cell name template")
	}
}
