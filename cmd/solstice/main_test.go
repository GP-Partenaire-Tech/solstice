package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersionFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "solstice "+version) {
		t.Errorf("expected version output to contain %q, got %q", "solstice "+version, stdout.String())
	}
}

func TestRunWithValidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "solstice.yaml")
	if err := os.WriteFile(path, []byte("host: 127.0.0.1\nport: 8181\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--config", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "127.0.0.1:8181") {
		t.Errorf("expected stdout to include configured address, got %q", stdout.String())
	}
}

func TestRunWithMissingConfigReturnsError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--config", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected non-zero exit code for missing config, got 0")
	}
	if stderr.Len() == 0 {
		t.Errorf("expected error message on stderr")
	}
}
