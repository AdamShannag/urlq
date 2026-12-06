ADAPTERS := adapters/urlqgoqu adapters/urlqbob adapters/urlqjet adapters/urlqhuma
MODULES  := . $(ADAPTERS)
ALL      := $(MODULES) integration examples/server

export GOWORK := off

.PHONY: help test lint fmt vet vuln tidy integration bench fuzz js js-install demo pages

help: ## List the targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

test: ## Unit tests for the core and every adapter, with the race detector
	@for m in $(MODULES); do (cd $$m && go test -race ./...) || exit 1; done

lint: ## golangci-lint on every Go module
	@for m in $(ALL); do (cd $$m && golangci-lint run ./...) || exit 1; done

fmt: ## Format every Go module (gofumpt, goimports)
	@for m in $(ALL); do (cd $$m && golangci-lint fmt ./...) || exit 1; done

vet: ## go vet on every Go module
	@for m in $(ALL); do (cd $$m && go vet ./...) || exit 1; done

vuln: ## govulncheck on every Go module
	@for m in $(ALL); do (cd $$m && go run golang.org/x/vuln/cmd/govulncheck@latest ./...) || exit 1; done

tidy: ## go mod tidy on every Go module
	@for m in $(ALL); do (cd $$m && go mod tidy) || exit 1; done

integration: ## Database tests; needs Docker for PostgreSQL and MySQL
	cd integration && go test -count=1 -race ./...

bench: ## Parser benchmarks
	go test -run='^$$' -bench=. -benchmem .

fuzz: ## Fuzz the parser for 60s
	go test -run='^$$' -fuzz=FuzzParse -fuzztime=60s .

js-install:
	cd js && pnpm install --frozen-lockfile

js: js-install ## Test, type-check and build the npm packages and demos
	cd js && pnpm test && pnpm check && pnpm build

demo: ## Run the playground on http://localhost:8080
	cd examples && docker compose up --build

pages: ## Build the static playground into examples/dist
	examples/pages.sh
