package main

import (
	"os"
	"testing"
)

func TestRunInitializationFailure(t *testing.T) {
	dir := t.TempDir()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(originalDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir() error = %v", err)
	}

	if got := run(); got != exitCodeError {
		t.Fatalf("run() = %d, want %d", got, exitCodeError)
	}
}

func TestExitCodes(t *testing.T) {
	t.Parallel()

	if exitCodeSuccess != 0 {
		t.Fatalf("exitCodeSuccess = %d, want 0", exitCodeSuccess)
	}
	if exitCodeError != 1 {
		t.Fatalf("exitCodeError = %d, want 1", exitCodeError)
	}
}
