# Curator Pulse (`curator-pulse-go` / `curator-pulse`) — Curator & Curator Host Launch Specification

- **Repository / Go Module:** `github.com/relux-works/curator-pulse-go` (canonical CLI binary: `curator-pulse`; default descriptive config/state directory: `~/.curator/pulse`)
- **Axiloom Project:** `Curator Pulse` (`curator-pulse`, `proj_xd5glidyhdre7dpgbkmv47uoum`, bound via local gitignored `.axiloom.json`)
- **Required Profile:** `tech-lead` (`ap-role-tech-lead`, from `https://github.com/relux-works/agentic-profiles`)
- **Session Host / Supervisor:** `curator-host` (default home: `~/.curator/host`)
- **Environment Manager:** `curator` (`CURATOR_PROFILE=tech-lead`)

## 1. How to Launch a Supervised Lead or Worker Session

Never launch an unsupervised agent session without its resolved Curator profile environment and `curator-host` supervision. Discover enabled harnesses and current-generation models via `curator runtime guide`.

### Step A — Verify / Sync Profile Environment
```bash
curator profile sync tech-lead
curator runtime guide
```

### Step B — Start Session Under `curator-host` with `WakeHook` & `GoalChain`
```bash
EXEC_ID="curator-pulse-lead"
WORKSPACE="$PWD"

# Start supervised session with automatic supervisor WakeHooks
# (notifies supervisor on intervention_needed, goal_stalled, goal_completed)
curator-host start \
  --execution "$EXEC_ID" \
  --mode interactive \
  --interactive-backend native \
  --workspace "$WORKSPACE" \
  --supervisor cto \
  --auto-supervisor-hook=true \
  --detach

# Orient inside the session
curator-host guide

# Optional: attach a GoalChain (use distinct plain objectives without "::")
curator-host goal set \
  --execution "$EXEC_ID" \
  --step "Orient via axiloom guide --with-status and execute assigned slice" \
  --step "Run offloaded Go vet and race suite plus axiloom validate --strict (0/0)"
```

Alternatively, declare and launch configured seats via `curator-host up <seat>`.

The Lead adversarially reviews worker diffs and offloads heavy Go vet, test, and
race suites (`go vet -p 2 ./...`, `go test -race -p 2 -count=1 ./...`) to a
`secondary` build host over SSH using a private `0700` `TMPDIR` under
`$HOME/Library/Caches` so Pulse's strict nonsymlink, non-group-writable ancestry
checks pass.

## 2. Profile Governance Rule
- **Do NOT create ad-hoc or duplicate profiles.** If a worker requires a new capability or profile change, request it from the CTO (`cto`) so `relux-works/agentic-profiles` remains a single clean taxonomy.
