package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testCallerEnvKeys = []string{
	"CURATOR_PULSE_AGENT",
	"HALIGWARD_PULSE_AGENT",
	"ARCHON_PULSE_AGENT",
	"SWARMA_PULSE_AGENT",
	"A2A_AGENT",
}

// Re-enter the compiled test executable to exercise main's real exit and streams.
func TestMainEntrypoint(t *testing.T) {
	const childKey = "CURATOR_PULSE_ENTRYPOINT_TEST"
	if os.Getenv(childKey) == "1" {
		for i, arg := range os.Args {
			if arg == "--" {
				os.Args = append([]string{"curator-pulse"}, os.Args[i+1:]...)
				main()
				return
			}
		}
		t.Fatal("missing child argument separator")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		code int
		rule string
	}{
		{"usage", nil, 2, "usage"},
		{"help-extra-arg", []string{"--help", "extra"}, 2, "usage"},
		{"version-extra-arg", []string{"--version", "extra"}, 2, "usage"},
		{"me-help-forbidden", []string{"me", "--help"}, 2, "usage"},
		{"missing-caller", []string{"me", "--local-unsigned", "--card", "/synthetic/missing-card.yaml", "--revision", "sha256:" + strings.Repeat("0", 64), "--format", "json"}, 1, "caller_context"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range testCallerEnvKeys {
				t.Setenv(key, "")
			}
			t.Setenv(childKey, "1")
			args := append([]string{"-test.run=^TestMainEntrypoint$", "--"}, tc.args...)
			cmd := exec.Command(executable, args...)
			var out, diagnostics bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &diagnostics
			err := cmd.Run()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != tc.code || out.Len() != 0 || diagnostics.String() != "RULE "+tc.rule+": $\n" {
				t.Fatalf("exit error %v; stdout %q; stderr %q", err, out.String(), diagnostics.String())
			}
		})
	}
	for _, tc := range []struct {
		name     string
		args     []string
		contains string
	}{
		{"help", []string{"--help"}, "curator-pulse me --local-unsigned"},
		{"version", []string{"--version"}, "curator-pulse "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(childKey, "1")
			args := append([]string{"-test.run=^TestMainEntrypoint$", "--"}, tc.args...)
			cmd := exec.Command(executable, args...)
			var out, diagnostics bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &diagnostics
			if err := cmd.Run(); err != nil || diagnostics.Len() != 0 || !strings.Contains(out.String(), tc.contains) {
				t.Fatalf("exit error %v; stdout %q; stderr %q", err, out.String(), diagnostics.String())
			}
		})
	}
	t.Run("positive-curator-env", func(t *testing.T) {
		raw, err := os.ReadFile("../../docs/fixtures/v4/full/source-v3.json")
		if err != nil {
			t.Fatal(err)
		}
		dir, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0700); err != nil {
			t.Fatal(err)
		}
		cardPath := filepath.Join(dir, "product-card.yaml")
		if err := os.WriteFile(cardPath, raw, 0600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		for _, key := range testCallerEnvKeys {
			t.Setenv(key, "")
		}
		t.Setenv("CURATOR_PULSE_AGENT", "station_beacon_orch")
		t.Setenv(childKey, "1")
		cmd := exec.Command(executable, "-test.run=^TestMainEntrypoint$", "--", "me", "--local-unsigned", "--card", cardPath, "--revision", "sha256:"+hex.EncodeToString(sum[:]), "--format", "json")
		var out, diagnostics bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &diagnostics
		if err := cmd.Run(); err != nil || diagnostics.Len() != 0 {
			t.Fatalf("exit error %v; stdout %q; stderr %q", err, out.String(), diagnostics.String())
		}
		var doc struct {
			Caller struct {
				Agent string `json:"agent"`
			} `json:"caller"`
			Self struct {
				ResolvedName string `json:"resolved_name"`
			} `json:"self"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("invalid json %v: %q", err, out.String())
		}
		if doc.Caller.Agent != "station_beacon_orch" || doc.Self.ResolvedName != "@station_beacon_orch:relux.works" {
			t.Fatalf("unexpected output: %+v", doc)
		}
	})
}
