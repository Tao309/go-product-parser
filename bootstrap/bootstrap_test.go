package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

func TestLoadEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("TEST_ENV_VALUE=loaded\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(originalDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir() error = %v", err)
	}
	if err := LoadEnvironment(); err != nil {
		t.Fatalf("LoadEnvironment() error = %v", err)
	}
	values, err := godotenv.Read(path)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if got := values["TEST_ENV_VALUE"]; got != "loaded" {
		t.Fatalf("TEST_ENV_VALUE = %q, want loaded", got)
	}
}

func TestLoadEnvironmentMissingFile(t *testing.T) {
	dir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(originalDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir() error = %v", err)
	}

	if err := LoadEnvironment(); err == nil {
		t.Fatal("LoadEnvironment() error = nil, want error")
	}
}
