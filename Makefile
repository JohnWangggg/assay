# The local release gate. CI spells the same core checks out as shell steps instead of
# invoking make (make is not native on every Windows runner); the overlap is enforced by
# TestCIAndMakefileRunTheSameGates.
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: check fmt vet test race eval cross build release

check: fmt vet test race eval
	@echo "check: all gates passed"

fmt:
	@unformatted=$$(gofmt -l internal cmd); \
	if [ -n "$$unformatted" ]; then echo "gofmt needed: $$unformatted"; exit 1; fi
	@echo "fmt: clean"

vet:
	$(GO) vet ./...

test:
	$(GO) test -count=1 ./...
	python3 -m unittest discover -s phase0 -p "test_*.py"

race:
	$(GO) test -race -count=1 ./...

eval:
	$(GO) run ./cmd/assay eval
	$(GO) run ./cmd/assay eval --bloat
	$(GO) run ./cmd/assay eval --value

# A build that only succeeds on this machine is the bug; run all four.
cross:
	@set -e; for target in linux/amd64 linux/arm64 darwin/arm64 windows/amd64; do \
		GOOS=$${target%/*} GOARCH=$${target#*/} CGO_ENABLED=0 \
		$(GO) build -o /dev/null ./cmd/assay; \
		echo "cross: $$target ok"; \
	done

build:
	$(GO) build -ldflags "-X github.com/johnwangggg/assay/internal/cli.Version=$(VERSION)" -o bin/assay ./cmd/assay
	@echo "build: bin/assay $(VERSION)"

# Tags are cut here, never by hand: goreleaser refuses to run on a dirty tree, and
# this target is what makes the tag and the binary carry the same version.
release:
	@test -n "$(VERSION)" || { echo "VERSION is required, e.g. make release VERSION=0.3.1"; exit 2; }
	@test -z "$$(git status --porcelain)" || { echo "worktree is dirty; commit first"; exit 2; }
	git tag -a "v$(VERSION)" -m "v$(VERSION)"
	./scripts/check_public_hygiene.sh
	git push origin "v$(VERSION)"
	goreleaser release --clean $(RELEASE_FLAGS)
