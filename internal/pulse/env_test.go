package pulse

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var callerAgentEnvKeys = []string{"CURATOR_PULSE_AGENT", "HALIGWARD_PULSE_AGENT", "ARCHON_PULSE_AGENT", "SWARMA_PULSE_AGENT", "A2A_AGENT"}

func clearCallerAgentEnv(t *testing.T) {
	t.Helper()
	for _, key := range callerAgentEnvKeys {
		t.Setenv(key, "")
	}
}

func setLegacyCallerAgent(t *testing.T, agent string) {
	t.Helper()
	clearCallerAgentEnv(t)
	t.Setenv("A2A_AGENT", agent)
}

func TestCallerAgentEnvFallback(t *testing.T) {
	raw := validBytes(t, fixture(t))
	path := writeFixture(t, ownDirectory(t), raw)
	args := []string{"me", "--local-unsigned", "--card", path, "--revision", "sha256:" + digest(raw), "--format", "json"}
	for selected, key := range callerAgentEnvKeys {
		for _, higher := range []string{"empty", "unset"} {
			t.Run(key+"/"+higher, func(t *testing.T) {
				clearCallerAgentEnv(t)
				for i := 0; i < selected; i++ {
					if higher == "unset" {
						if err := os.Unsetenv(callerAgentEnvKeys[i]); err != nil {
							t.Fatal(err)
						}
					}
				}
				// Conflicting lower-priority claims must never replace the selected caller.
				for i := selected + 1; i < len(callerAgentEnvKeys); i++ {
					t.Setenv(callerAgentEnvKeys[i], "station_beacon_orch")
				}
				t.Setenv(key, "station_aurora_keeper")
				var out, diagnostics bytes.Buffer
				if code := Run(args, &out, &diagnostics); code != 0 || diagnostics.Len() != 0 {
					t.Fatalf("exit %d; stdout %q; stderr %q", code, out.String(), diagnostics.String())
				}
				var result object
				if err := json.Unmarshal(out.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				caller := obj(result["caller"])
				if caller["agent"] != "station_aurora_keeper" || caller["cryptographically_verified"] != false || caller["trust"] != "single-user local trust" {
					t.Fatalf("unexpected caller: %v", caller)
				}
				if obj(result["self"])["resolved_name"] != "@station_aurora_keeper:relux.works" {
					t.Fatal("selected caller did not determine self")
				}
			})
		}
	}
}

func TestCallerAgentEnvMissing(t *testing.T) {
	// Caller refusal precedes file access, so this path need not exist.
	args := []string{"me", "--local-unsigned", "--card", "/synthetic/missing-card.yaml", "--revision", "sha256:" + digest(nil), "--format", "json"}
	for _, state := range []string{"empty", "unset", "mixed"} {
		t.Run(state, func(t *testing.T) {
			clearCallerAgentEnv(t)
			for i, key := range callerAgentEnvKeys {
				if state == "unset" || state == "mixed" && i%2 == 0 {
					if err := os.Unsetenv(key); err != nil {
						t.Fatal(err)
					}
				}
			}
			var out, diagnostics bytes.Buffer
			if code := Run(args, &out, &diagnostics); code != 1 || out.Len() != 0 || diagnostics.String() != "RULE caller_context: $\n" {
				t.Fatalf("exit %d; stdout %q; stderr %q", code, out.String(), diagnostics.String())
			}
		})
	}
}

func TestDefaultHomeDir(t *testing.T) {
	t.Run("curator-home-precedence", func(t *testing.T) {
		t.Setenv("CURATOR_PULSE_HOME", "/synthetic/curator-pulse/")
		t.Setenv("HALIGWARD_PULSE_HOME", "/synthetic/haligward-pulse")
		if got := DefaultHomeDir(); got != filepath.Clean("/synthetic/curator-pulse") {
			t.Fatalf("DefaultHomeDir = %q", got)
		}
	})
	t.Run("haligward-home-fallback", func(t *testing.T) {
		t.Setenv("CURATOR_PULSE_HOME", "")
		t.Setenv("HALIGWARD_PULSE_HOME", "/synthetic/haligward-pulse")
		if got := DefaultHomeDir(); got != filepath.Clean("/synthetic/haligward-pulse") {
			t.Fatalf("DefaultHomeDir = %q", got)
		}
	})
	t.Run("default-under-dot-curator-pulse", func(t *testing.T) {
		t.Setenv("CURATOR_PULSE_HOME", "")
		t.Setenv("HALIGWARD_PULSE_HOME", "")
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			t.Skip("no user home dir")
		}
		want := filepath.Join(home, ".curator", "pulse")
		if got := DefaultHomeDir(); got != want {
			t.Fatalf("DefaultHomeDir = %q; want %q", got, want)
		}
	})
}

func TestHelpAndVersion(t *testing.T) {
	for _, arg := range []string{"--help", "-h", "help"} {
		var out, diag bytes.Buffer
		if code := Run([]string{arg}, &out, &diag); code != 0 || diag.Len() != 0 || !strings.Contains(out.String(), "curator-pulse me --local-unsigned") || !strings.Contains(out.String(), "~/.curator/pulse") {
			t.Fatalf("%s: code=%d out=%q diag=%q", arg, code, out.String(), diag.String())
		}
	}
	for _, arg := range []string{"--version", "-v", "version"} {
		var out, diag bytes.Buffer
		if code := Run([]string{arg}, &out, &diag); code != 0 || diag.Len() != 0 || !strings.HasPrefix(out.String(), "curator-pulse ") || !strings.Contains(out.String(), "github.com/relux-works/curator-pulse-go") {
			t.Fatalf("%s: code=%d out=%q diag=%q", arg, code, out.String(), diag.String())
		}
	}
	for _, bad := range [][]string{{"--help", "extra"}, {"--version", "extra"}, {"me", "--help"}, {"me", "--version"}} {
		var out, diag bytes.Buffer
		if code := Run(bad, &out, &diag); code != 2 || out.Len() != 0 || diag.String() != "RULE usage: $\n" {
			t.Fatalf("%v: code=%d out=%q diag=%q", bad, code, out.String(), diag.String())
		}
	}
}
