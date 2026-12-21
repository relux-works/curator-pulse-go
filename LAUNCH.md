# Curator Pulse (`curator-pulse-go` / `curator-pulse`) — Curator & Sanctuary Launch Specification

- **Repository / Go Module:** `github.com/relux-works/curator-pulse-go` (canonical CLI binary: `curator-pulse`; default descriptive config/state directory: `~/.curator/pulse`)
- **Axiloom Project:** `proj_xd5glidyhdre7dpgbkmv47uoum` (bound via local gitignored `.axiloom.json`)
- **Required Profile:** `tech-lead` (from `https://github.com/relux-works/agentic-profiles`)
- **Supervisor:** `curator-sanctuary` (compatibility `haligward-sanctuary` / `archon-sanctuary`)
- **Environment Manager:** `curator` (compatibility `haligward` / `archon`)

Use `CURATOR_PROFILE=tech-lead` (older installations accept `HALIGWARD_PROFILE=tech-lead` or `ARCHON_PROFILE=tech-lead`). Substitute compatibility CLI names on installations that have not yet cut over.

## 1. How to Launch a Supervised Lead or Worker Session (Codex or Claude)

Never launch raw `codex` or `claude` without its resolved profile environment and Sanctuary supervision.

### Step A — Verify / Sync Profile Environment
```bash
curator profile sync tech-lead
```
Resolved managed homes:
- **Codex (`codex_cli`):** `CODEX_HOME="$HOME/.curator/environments/tech-lead/codex_cli"`
- **Claude (`claude_code`):** `CLAUDE_CONFIG_DIR="$HOME/.curator/environments/tech-lead/claude_code"`

### Step B — Start Session Under Sanctuary with `GoalChain` & `WakeHook`
```bash
EXEC_ID="curator-pulse-lead"
SHOME="$HOME/.curator/sanctuary"
WORKSPACE="$PWD"
mkdir -m 0700 -p "$SHOME/sessions/$EXEC_ID"

cat > "$SHOME/sessions/$EXEC_ID/plan.json" << PLAN
{
  "binary": "/opt/homebrew/bin/codex",
  "args": ["exec", "--dangerously-bypass-approvals-and-sandbox", "<YOUR_TASK_PROMPT>"],
  "cwd": "$WORKSPACE",
  "env": [
    "CODEX_HOME=$HOME/.curator/environments/tech-lead/codex_cli",
    "CURATOR_PROFILE=tech-lead",
    "CURATOR_PULSE_HOME=$HOME/.curator/pulse",
    "PATH=$HOME/.local/bin:/opt/homebrew/bin:/usr/bin:/bin"
  ]
}
PLAN

curator-sanctuary start \
  --home "$SHOME" --execution "$EXEC_ID" --adapter json-fixture --input-state idle \
  --vendor openai --model gpt-6.1-sol --reasoning high \
  --workspace "$WORKSPACE" --plan "$SHOME/sessions/$EXEC_ID/plan.json" &

# Attach WakeHook (wakes supervisor only when session + all spawned subagents are quiescent)
curator-sanctuary hooks add \
  --home "$SHOME" --execution "$EXEC_ID" --id "wake-supervisor" \
  --on "quiescent,goal_step,goal_completed,goal_stalled" \
  --notify-execution "cto"

# Attach Quiescence-Aware GoalChain (will NOT nudge while spawned subagents are running)
curator-sanctuary goal set \
  --home "$SHOME" --execution "$EXEC_ID" --grace-ms 1500 \
  --step "Step 1: Orient via axiloom guide --with-status and execute task" \
  --step "Step 2: Verify axiloom validate --strict (0/0)::axiloom validate --strict"
```

Current-generation worker harnesses use Codex `gpt-6.1-sol` or Claude
`claude-sonnet-5-5` through Sanctuary with the resolved profile environment. For
Claude, select its managed home and the matching vendor/model rather than the
Codex-specific plan above. The Lead adversarially reviews worker diffs and
offloads heavy Go test, race, and vet suites to a `secondary` build host (with a private
`0700` `TMPDIR` under `$HOME/Library/Caches`).

## 2. Profile Governance Rule
- **Do NOT create ad-hoc or duplicate profiles.** If a worker requires a new capability or profile change, request it from the CTO (`cto`) so `relux-works/agentic-profiles` remains a single clean taxonomy.
