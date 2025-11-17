SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin

## Go flags
export GOFLAGS = -mod=vendor

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of the package
# touch $1-$3 is used to allow cache busting in a CI environment
define go-install-tool
@[ -f "$(1)-$(3)" ] || { \
set -e ;\
TMP_DIR=$$(mktemp -d) ;\
cd $$TMP_DIR ;\
go mod init tmp ;\
echo "Removing any outdated version of $(1)";\
rm -f $(1)*;\
echo "Downloading $(2)@$(3)" ;\
GOBIN=$(LOCALBIN) GOFLAGS="-mod=mod" go install "$(2)@$(3)" ;\
touch "$(1)-$(3)";\
rm -rf $$TMP_DIR ;\
}
endef

## Tool Binaries
GOIMPORTS_REVISER = $(LOCALBIN)/goimports-reviser
GOFUMPT = $(LOCALBIN)/gofumpt
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

## Tool Versions
GOIMPORTS_REVISER_VERSION = v3.9.1
GOFUMPT_VERSION = v0.8.0
GOLANGCI_LINT_VERSION = v2.1.6


.PHONY: all
all: help

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk command is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)


##@ Development Tools

$(LOCALBIN):
	mkdir -p $(LOCALBIN)

.PHONY: tool-goimports-reviser
tool-goimports-reviser: $(GOIMPORTS_REVISER) ## Install goimports-reviser development tool
$(GOIMPORTS_REVISER): $(LOCALBIN)
	$(call go-install-tool,$(GOIMPORTS_REVISER),github.com/incu6us/goimports-reviser/v3,$(GOIMPORTS_REVISER_VERSION))

.PHONY: tool-gofumpt
tool-gofumpt: $(GOFUMPT) ## Install gofumpt development tool
$(GOFUMPT): $(LOCALBIN)
	$(call go-install-tool,$(GOFUMPT),mvdan.cc/gofumpt,$(GOFUMPT_VERSION))

.PHONY: tool-golangci-lint
tool-golangci-lint: $(GOLANGCI_LINT) ## Install golangci-lint development tool
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

.PHONY: tools
tools: tool-goimports-reviser tool-gofumpt tool-golangci-lint ## Install all development tools


##@ Development

.PHONY: fmt
fmt: gofumpt goimports-reviser ## Format code

.PHONY: gofumpt
gofumpt: tool-gofumpt ## Format code with gofumpt (strict formatting)
	$(GOFUMPT) -w ./cmd ./internal

.PHONY: goimports-reviser
goimports-reviser: tool-goimports-reviser ## Format code and fix imports.
	$(GOIMPORTS_REVISER) $(GOIMPORTS_REVISER_ARGS) -recursive ./cmd ./internal

.PHONY: lint
lint: tool-golangci-lint ## Run golangci-lint against code.
	$(GOLANGCI_LINT) run

.PHONY: test
test: ## Run tests.
	go test -v ./...


##@ Build

.PHONY: build
build: ## Build the CLI binary
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o dist/tg-summarize cmd/tg-summarize/main.go

.PHONY: install
install: build ## Install tg-summarize to ~/.local/bin
	@if [ -d "$$HOME/.local/bin" ]; then \
		echo "Installing tg-summarize to ~/.local/bin"; \
		cp dist/tg-summarize $$HOME/.local/bin/tg-summarize; \
		chmod +x $$HOME/.local/bin/tg-summarize; \
		echo "Installed successfully! Make sure ~/.local/bin is in your PATH"; \
	else \
		echo "Error: ~/.local/bin does not exist"; \
		echo "Create it with: mkdir -p ~/.local/bin"; \
		exit 1; \
	fi

##@ CI

.PHONY: test-ci
test-ci: ## Run tests in CI
	GOFLAGS="" go test -coverprofile=coverage.out ./...
	GOFLAGS="" go tool cover -func=coverage.out

.PHONY: format-ci
format-ci: tool-gofumpt tool-goimports-reviser ## Check code formatting in CI
	@echo "Checking gofumpt..."
	@FILES=$$($(GOFUMPT) -l ./cmd ./internal); \
	if [ -n "$$FILES" ]; then \
		echo "Error: The following files need formatting (run 'make fmt'):"; \
		echo "$$FILES"; \
		exit 1; \
	fi
	@echo "Checking goimports-reviser..."
	@$(GOIMPORTS_REVISER) $(GOIMPORTS_REVISER_ARGS) -list-diff -recursive ./cmd ./internal >/dev/null 2>&1; \
	if [ $$? -ne 0 ]; then \
		echo "Error: Files need import formatting (run 'make fmt')"; \
		$(GOIMPORTS_REVISER) $(GOIMPORTS_REVISER_ARGS) -list-diff -recursive ./cmd ./internal 2>/dev/null || true; \
		exit 1; \
	fi
	@echo "All files are properly formatted!"

.PHONY: lint-ci
lint-ci: tool-golangci-lint ## Run linters in CI
	GOFLAGS="" $(GOLANGCI_LINT) run

.PHONY: build-ci
build-ci: ## Build the CLI
	GOFLAGS="" CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o dist/tg-summarize cmd/tg-summarize/main.go

