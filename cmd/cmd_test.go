package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunListLangs(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := Run([]string{"-list-langs"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Available languages:") {
		t.Fatalf("stdout = %q, want languages heading", output)
	}

	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunInvalidFormat(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := Run([]string{"-format", "html"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for invalid format, got nil")
	}

	if !strings.Contains(err.Error(), "invalid format") {
		t.Fatalf("error = %q, want invalid format error", err)
	}
}

func TestParseArgsDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := parseArgs(nil, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("parseArgs error = %v", err)
	}

	if cfg.lang == "" || cfg.mode == "" || cfg.format == "" {
		t.Fatalf("unexpected zero defaults: %+v", cfg)
	}
}

func TestRunHelpDoesNotReturnError(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := Run([]string{"-h"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run help error = %v", err)
	}

	output := stderr.String()
	if !strings.Contains(output, "standupgen [options]") {
		t.Fatalf("stderr = %q, want custom usage", output)
	}
	if !strings.Contains(output, "┏━┓") {
		t.Fatalf("stderr = %q, want banner", output)
	}
}

func TestRunVersion(t *testing.T) {
	t.Parallel()

	oldCommit := Commit
	oldBuildDate := BuildDate
	Commit = "abc123def456"
	BuildDate = "2026-03-18T12:00:00Z"
	defer func() {
		Commit = oldCommit
		BuildDate = oldBuildDate
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := Run([]string{"-version"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run version error = %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "abc123def456") {
		t.Fatalf("stdout = %q, want commit", output)
	}
	if !strings.Contains(output, "2026-03-18T12:00:00Z") {
		t.Fatalf("stdout = %q, want build date", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
