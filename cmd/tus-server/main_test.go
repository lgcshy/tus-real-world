package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"version"}, &out, &errOut, func(string) string { return "" })
	if code != 0 {
		t.Fatalf("run(version) code = %d, want 0, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "version") {
		t.Fatalf("version output missing, got: %s", out.String())
	}
}

func TestRunCheckConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(`upload_password: "pass"
token_secret: "secret"
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"check-config", "--config", cfgPath}, &out, &errOut, func(string) string { return "" })
	if code != 0 {
		t.Fatalf("run(check-config) code = %d, want 0, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Configuration valid") {
		t.Fatalf("check-config output missing success marker, got: %s", out.String())
	}
}
