AXILOOM ?= axiloom
GO ?= go
GO_FLAGS ?= -p 2
GOTOOLCHAIN ?= local
PULSE_HOME ?= $(HOME)/.curator/pulse

.PHONY: spec-sync spec-sync-dry-run vet test test-race build

spec-sync:
	$(AXILOOM) spec sync --commit

spec-sync-dry-run:
	$(AXILOOM) spec sync --dry-run

vet:
	$(GO) vet $(GO_FLAGS) ./...

test:
	@set -eu; \
	base="$${PULSE_TEST_TMP_BASE:-$$HOME/Library/Caches}"; \
	mkdir -p "$$base"; \
	tmp="$$(mktemp -d "$$base/pulse-tests.XXXXXX")"; \
	trap 'rm -rf "$$tmp"' EXIT; \
	chmod 700 "$$tmp"; \
	TMPDIR="$$tmp" $(GO) test $(GO_FLAGS) -count=1 ./...

test-race:
	@set -eu; \
	base="$${PULSE_TEST_TMP_BASE:-$$HOME/Library/Caches}"; \
	mkdir -p "$$base"; \
	tmp="$$(mktemp -d "$$base/pulse-tests.XXXXXX")"; \
	trap 'rm -rf "$$tmp"' EXIT; \
	chmod 700 "$$tmp"; \
	TMPDIR="$$tmp" $(GO) test -race $(GO_FLAGS) -count=1 ./...

build:
	@set -eu; \
	out="$${OUT_DIR:-$$(mktemp -d "$${TMPDIR:-/tmp}/pulse-bin.XXXXXX")}"; \
	mkdir -p "$$out"; \
	for bin in curator-pulse pulse haligward-pulse card-v4-validate card-v4-convert card-v4-check-change; do \
		GOTOOLCHAIN=$(GOTOOLCHAIN) $(GO) build -trimpath -mod=readonly $(GO_FLAGS) -o "$$out/$$bin" "./cmd/$$bin"; \
	done; \
	printf 'built binaries in %s (default home: %s)\n' "$$out" "$(PULSE_HOME)"
