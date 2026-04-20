package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintConfig(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"print-config"}, &out, &errOut, func(string) string { return "" })
	if code != 0 {
		t.Fatalf("run(print-config) code = %d, want 0, stderr = %s", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{"listen_addr:", "token_secret:", "storage:", "type: \"file\""} {
		if !strings.Contains(text, want) {
			t.Fatalf("print-config missing %q in:\n%s", want, text)
		}
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"wat"}, &out, &errOut, func(string) string { return "" })
	if code != 2 {
		t.Fatalf("run(wat) code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("stderr missing unknown command, got %s", errOut.String())
	}
}
