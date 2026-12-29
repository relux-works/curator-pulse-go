# Curator Pulse (`curator-pulse-go` / `curator-pulse`) — Workspace Instructions

- **Repository / Go Module:** `github.com/relux-works/curator-pulse-go` (canonical CLI binary: `curator-pulse`; compatibility entrypoints: `cmd/pulse`, `cmd/haligward-pulse`; default descriptive config/state directory: `~/.curator/pulse`).
- **Axiloom Board:** `Haligward Pulse` (historical slug `archon-pulse`, `proj_xd5glidyhdre7dpgbkmv47uoum`), bound via local `.axiloom.json` (gitignored).
- **Lead Role Profile:** `tech-lead (ap-role-tech-lead)` supervised under `curator-host` (see `LAUNCH.md` for launch runbook).
- **Orientation:** Run `axiloom guide --with-status`, `axiloom validate --strict`, and `curator-host guide` at session start (offline read-only reviews use `.spec/` or supplied files instead).
- **Go verification:** Offload heavy Go test, race, and vet suites (`go test -race -count=1 ./...`) to a `secondary` build host over SSH using a private `0700` `TMPDIR` under `$HOME/Library/Caches` so Pulse's strict non-symlink/no-group-write ancestry checks pass.
- **Scope:** Cryptographic agent presence, cardv4/cardpublish, and fleet liveness telemetry.
