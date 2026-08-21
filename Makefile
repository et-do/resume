HUGO ?= hugo
GO   ?= go

# --bind so the dev server is reachable from outside the container.
SERVE_FLAGS ?= --bind 0.0.0.0 --disableFastRender --navigateToChanged

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: serve
serve: ## Live-reload dev server on http://localhost:1313
	$(HUGO) server $(SERVE_FLAGS)

.PHONY: build
build: validate ## Build the production site into public/
	$(HUGO) build --gc --minify
	$(GO) -C tools run ./cmd/resume export > public/resume.json

.PHONY: validate
validate: ## Check data/resume.yaml
	$(GO) -C tools run ./cmd/resume validate

.PHONY: export
export: ## Write resume.json (JSON Resume format) to the repo root
	$(GO) -C tools run ./cmd/resume export > resume.json

.PHONY: test
test: ## Vet and test the Go tool
	$(GO) -C tools vet ./...
	$(GO) -C tools test ./...

.PHONY: fmt
fmt: ## Format Go sources
	$(GO) -C tools fmt ./...

.PHONY: clean
clean: ## Remove build output
	rm -rf public resources .hugo_build.lock resume.json
