.DEFAULT_GOAL := help
.PHONY: help verify build lint test scan smoke fmt install docker docker-push release release-dry release-pin release-plugin clean

# Optional local settings, for the tokens the publishing targets need and for
# anything else you would rather not retype: GITHUB_TOKEN for `make release`,
# NOETO_TOKEN for `make smoke`.
#
# Read by make rather than by a shell, so the lines are plain KEY=value — no
# `export`, no quotes, and a `#` anywhere starts a comment. `export` on its own
# line passes them to the recipes. Read first so a VERSION set here wins over
# the `?=` below.
#
# Gitignored and kept out of the build context. It holds a token that can
# publish under your name, in plain text, which is the trade for not typing it.
-include .env
export

BIN     := noeto-mcp
GIT_SHA := $(shell git rev-parse --short HEAD 2>/dev/null || echo nogit)
VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || echo $(GIT_SHA))

# GHCR rather than the ECR repository noeto-api pushes to: that one is private
# and exists to feed one deployment. This image is the distribution channel —
# it has to be publicly pullable by anyone who uses noeto, and it belongs beside
# the source in the same GitHub org.
IMAGE := ghcr.io/noeto-tasks/noeto-mcp

# Update via: curl -s https://api.github.com/repos/golangci/golangci-lint/releases/latest | grep '"tag_name"'
GOLANGCI_LINT_VERSION := v2.14.0
GOLANGCI_LINT := ./bin/golangci-lint

# Update via: curl -s https://api.github.com/repos/goreleaser/goreleaser/releases/latest | grep '"tag_name"'
GORELEASER_VERSION := v2.17.1
GORELEASER := ./bin/goreleaser

GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.11.0

TRIVY_IMAGE ?= aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36
GITLEAKS_IMAGE ?= ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f

# Scanners run in containers with the repo and its git dir mounted at their host paths, so a
# worktree's .git pointer file still resolves inside the container.
GIT_COMMON_DIR := $(abspath $(shell git rev-parse --git-common-dir 2>/dev/null))
SCANNER := docker run --rm -v $(CURDIR):$(CURDIR) -v $(GIT_COMMON_DIR):$(GIT_COMMON_DIR) -w $(CURDIR) \
	-v noeto-trivy-cache:/root/.cache/trivy \
	-e GIT_CONFIG_COUNT=1 -e GIT_CONFIG_KEY_0=safe.directory -e GIT_CONFIG_VALUE_0="*"
TRIVY_GATE := --quiet --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1

# One check: a single line when it passes, its whole output when it fails. VERBOSE=1 streams it.
# On a terminal that line is redrawn while the check runs, with the check's newest output line.
STEP = sh -c 'label=$$0; if [ -n "$(VERBOSE)" ]; then echo "▸ $$label"; exec "$$@"; fi; \
	ok=✓; ko=✗; live=; if [ -t 1 ] && [ -z "$$NO_COLOR" ]; then ok="\033[32m✓\033[0m"; ko="\033[31m✗\033[0m"; live=1; fi; \
	log=$$(mktemp); t=$$(date +%s); "$$@" >"$$log" 2>&1 & pid=$$!; \
	trap "kill $$pid 2>/dev/null; rm -f $$log; exit 130" INT TERM; \
	w=$$(($$(tput cols 2>/dev/null || echo 80) - 36)); esc=$$(printf "\033"); \
	while [ -n "$$live" ] && kill -0 $$pid 2>/dev/null; do \
		last=$$(tail -n 50 "$$log" | tr -d "\r" | sed "s/$$esc\[[0-9;]*[A-Za-z]//g" | grep -v "^[[:space:]]*$$" | tail -n 1 | cut -c1-$$w); \
		printf "\r\033[K  \033[2m▸\033[0m %-18s %4ss  \033[2m%s\033[0m" "$$label" $$(($$(date +%s) - t)) "$$last"; sleep 0.3; done; \
	wait $$pid; rc=$$?; s=$$(($$(date +%s) - t)); [ -n "$$live" ] && printf "\r\033[K"; \
	sum=$$(grep -Eo "[0-9]+ (tests|passed|problems)[^)]*\)?" "$$log" | paste -sd ";" - | sed "s/;/; /g"); \
	if [ $$rc -eq 0 ]; then printf "  %b %-18s %4ss  %s\n" "$$ok" "$$label" "$$s" "$$sum"; \
	else printf "  %b %-18s %4ss\n" "$$ko" "$$label" "$$s"; cat "$$log"; fi; rm -f "$$log"; exit $$rc'

help:
	@printf 'Usage: make <target>\n'
	@awk 'BEGIN {FS = ":.*## "} /^##@ / {printf "\n%s\n", substr($$0, 5)} /^[a-zA-Z0-9_.-]+:.*## / {printf "  %-20s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

##@ Checks
verify: build lint test scan ## All checks

build: ## Build binary
	@mkdir -p tmp
	@$(STEP) build go build -trimpath -ldflags="-X main.version=$(VERSION)" -o tmp/$(BIN) .

test: ## Unit tests
	@$(STEP) "unit tests" go test ./...

# Installed with `go install` rather than the upstream shell script. That
# script's checksum verification has failed for the darwin/arm64 asset of
# v2.12.2 (consistently, so a bad entry rather than a corrupted download) and
# again for v2.14.0. `go install` verifies through the Go checksum database instead,
# which is a different and at least as trustworthy path. Revisit if upstream
# fixes it; do not "solve" this by passing --no-verify to the script.
lint: ## golangci-lint, go.mod tidy
	@if ! $(GOLANGCI_LINT) version 2>/dev/null | grep -q "version $(GOLANGCI_LINT_VERSION:v%=%) "; then \
		echo "installing golangci-lint $(GOLANGCI_LINT_VERSION)"; \
		GOBIN=$(CURDIR)/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION); \
	fi
	@$(STEP) golangci-lint $(GOLANGCI_LINT) run
	@$(STEP) "go mod tidy" go mod tidy -diff

scan: ## Vulnerability and secret scans
	@$(STEP) govulncheck go run $(GOVULNCHECK) ./...
	@$(STEP) "trivy fs" $(SCANNER) $(TRIVY_IMAGE) fs --scanners vuln,misconfig $(TRIVY_GATE) .
	@$(STEP) "trivy image" sh -c 'docker build -q -t $(BIN):scan . && \
		$(SCANNER) -v /var/run/docker.sock:/var/run/docker.sock $(TRIVY_IMAGE) image $(TRIVY_GATE) $(BIN):scan'
	@$(STEP) gitleaks $(SCANNER) $(GITLEAKS_IMAGE) git --redact --no-banner .

##@ Develop
# The drift check this repo needs because it lives outside noeto-api and so is
# not covered by that repo's `make openapi-check`. Reads only.
smoke: ## API contract against a running noeto (NOETO_TOKEN)
	@: "$${NOETO_TOKEN:?set NOETO_TOKEN to a noeto_pat_ token — issue one under Settings → Access tokens}"
	go test ./internal/tools -run TestSmoke -count=1 -v

# Installs to GOBIN, which is the path that goes in the agent host's config.
# A relative path there breaks the moment the host is started from elsewhere.
install: ## Install into GOBIN
	go install -trimpath -ldflags="-X main.version=$(VERSION)" .
	@echo "==> $$(go env GOBIN 2>/dev/null || echo $$(go env GOPATH)/bin)/$(BIN)"

fmt: ## Format code, tidy go.mod
	gofmt -w .
	go mod tidy

##@ Release
# The distribution channel: a user with Docker needs no Go, no Node, and no
# unquarantining — the config is `docker run -i --rm`, and stdio rides the pipe.

docker: ## Build image locally
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) -t $(IMAGE):latest .
	@echo "==> $(IMAGE):$(VERSION)"

# Both architectures, because the people this reaches are on Apple Silicon and
# on x86 in roughly equal numbers, and a single-arch image fails on the other
# with an exec-format error that says nothing about architecture.
#
# buildx pushes multi-arch directly; there is no local image to `docker push`
# afterwards, which is why this is one target and not two.
docker-push: ## Build and push image to GHCR
	docker buildx build --platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(VERSION) \
		-t $(IMAGE):$(VERSION) -t $(IMAGE):latest \
		--push .
	@echo "==> pushed $(IMAGE):$(VERSION) (amd64, arm64)"

# The channel for the people the other two miss: the image needs Docker and
# `make install` needs a Go toolchain and a clone. This one needs neither —
# a prebuilt binary from a GitHub Release, or `brew install`.
#
# The Release workflow runs this after tagging; the tag is what names the
# artifacts and stamps the version into the binary.

$(GORELEASER):
	@echo "goreleaser not found — installing $(GORELEASER_VERSION)"
	GOBIN=$(CURDIR)/bin go install github.com/goreleaser/goreleaser/v2@$(GORELEASER_VERSION)

release-dry: $(GORELEASER) ## Build release artifacts, publish nothing
	$(GORELEASER) release --snapshot --clean --skip=publish

# goreleaser refuses to run without a tag on HEAD and a clean tree, which is the
# behaviour we want: an artifact named after a commit it was not built from is
# worse than no artifact. GITHUB_TOKEN needs `repo` scope — the release lands
# here — and the cask commit to noeto-tasks/homebrew-tap uses HOMEBREW_TAP_TOKEN
# when it is set, GITHUB_TOKEN otherwise.
release: $(GORELEASER) ## Publish tagged release to GitHub and Homebrew
	@: "$${GITHUB_TOKEN:?set GITHUB_TOKEN to a token with repo scope}"
	HOMEBREW_TAP_TOKEN="$${HOMEBREW_TAP_TOKEN:-$$GITHUB_TOKEN}" $(GORELEASER) release --clean

# Shipping a plugin version is four things that have to agree: the image tag
# pinned in .mcp.json, the README and server.json, the version in the three
# manifests, the git tag, and what is actually in GHCR. The Release workflow in
# .github/workflows/release.yml is the normal way; release-plugin is the same
# sequence from a laptop, for when Actions is unavailable.
#
# RELEASE is plain semver — 0.2.1. The git tag and the image tag carry a `v`,
# the two plugin manifests do not; that mismatch is the whole reason this is a
# target and not a sed one-liner in someone's shell history.
#
# The order is the point. Everything local and reversible runs first, and the
# image is pushed *before* the commit that pins it becomes public, so no failure
# can leave the plugin pinned to a tag that does not exist in GHCR. If a step
# after the commit fails, undo with:
#   git tag -d v<version> && git reset --hard HEAD~1

PLUGIN_MANIFEST      := plugins/noeto/.claude-plugin/plugin.json
MARKETPLACE_MANIFEST := .claude-plugin/marketplace.json
REGISTRY_MANIFEST    := server.json
PINNED_FILES         := plugins/noeto/.mcp.json README.md $(REGISTRY_MANIFEST)

release-pin: ## Write RELEASE into image tags and manifests
	@[ -n "$(RELEASE)" ] || { echo "set RELEASE to the new version, without a leading v — e.g. make release-pin RELEASE=0.2.1"; exit 1; }
	@echo "$(RELEASE)" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "RELEASE must be plain semver with no leading v, got: $(RELEASE)"; exit 1; }
# perl, not `sed -i`, because the in-place flag takes an argument on BSD and not
# on GNU, and this runs on both.
	IMG='$(IMAGE)' TAG='v$(RELEASE)' perl -pi -e 's/\Q$$ENV{IMG}\E:[\w.-]+/$$ENV{IMG}:$$ENV{TAG}/g' $(PINNED_FILES)
	VER='$(RELEASE)' perl -pi -e 's/("version"\s*:\s*)"[^"]*"/$$1"$$ENV{VER}"/' $(PLUGIN_MANIFEST) $(MARKETPLACE_MANIFEST) $(REGISTRY_MANIFEST)

release-plugin: $(GORELEASER) ## Ship a plugin version from a laptop (RELEASE=0.2.1)
	@[ -n "$(RELEASE)" ] || { echo "set RELEASE to the new version, without a leading v — e.g. make release-plugin RELEASE=0.2.1"; exit 1; }
	@[ -z "$$(git status --porcelain)" ] || { echo "working tree is dirty — commit or stash first"; exit 1; }
	@[ "$$(git rev-parse --abbrev-ref HEAD)" = "main" ] || { echo "not on main — this repo releases from main"; exit 1; }
	@! git rev-parse -q --verify "refs/tags/v$(RELEASE)" >/dev/null || { echo "tag v$(RELEASE) already exists"; exit 1; }
# Checked here rather than in `release`, where it would fail after the image and
# the commit are already public and there is nothing left to undo cheaply.
	@: "$${GITHUB_TOKEN:?set GITHUB_TOKEN to a token with repo scope}"
	$(MAKE) test lint
	$(MAKE) release-pin RELEASE=$(RELEASE)
	@if command -v claude >/dev/null 2>&1; then claude plugin validate .; \
	else echo "claude not on PATH — skipping manifest validation"; fi
	git add $(PINNED_FILES) $(PLUGIN_MANIFEST) $(MARKETPLACE_MANIFEST)
	git commit -m "release: plugin v$(RELEASE)"
	git tag -a "v$(RELEASE)" -m "v$(RELEASE)"
# VERSION is passed explicitly: it defaults to `git describe --exact-match`,
# which is right here, but leaving the image tag to a default at the one moment
# it must match the pin is how the pin and the image drift apart.
	$(MAKE) docker-push VERSION=v$(RELEASE)
	git push origin main --follow-tags
	$(MAKE) release
	@if command -v claude >/dev/null 2>&1; then \
		claude plugin marketplace update noeto-mcp; \
		claude plugin update noeto@noeto-mcp; \
		echo "==> restart Claude Code to load noeto v$(RELEASE)"; \
	else echo "claude not on PATH — update the plugin by hand"; fi

##@ Other
clean: ## Remove build artifacts
	rm -rf tmp dist
