HUGO ?= hugo
GO   ?= go

# Rendering the PDF needs a headless Chrome. Override CHROME to point at one.
CHROME ?= $(shell command -v chromium || command -v chromium-browser \
	|| command -v google-chrome || command -v google-chrome-stable)
PDF_PORT ?= 8123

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

.PHONY: pdf
pdf: ## Render resume.pdf (needs Chrome or Chromium)
	@test -n "$(CHROME)" || { \
		echo "make pdf: no Chrome or Chromium on PATH. Install one, or run"; \
		echo "          make pdf CHROME=/path/to/chrome"; \
		exit 1; }
	@rm -rf .pdfbuild
	@# The deployed build points at the production baseURL, so its stylesheet
	@# would be fetched from the live site. Render from a local-baseURL copy.
	$(HUGO) build --gc --minify --baseURL http://localhost:$(PDF_PORT)/ -d .pdfbuild
	@python3 -m http.server $(PDF_PORT) --directory .pdfbuild >/dev/null 2>&1 & \
		server=$$!; \
		trap "kill $$server 2>/dev/null" EXIT; \
		sleep 2; \
		"$(CHROME)" --headless --disable-gpu --no-sandbox --no-pdf-header-footer \
			--print-to-pdf=resume.pdf http://localhost:$(PDF_PORT)/ 2>/dev/null
	@rm -rf .pdfbuild
	@echo "wrote resume.pdf"

.PHONY: test
test: ## Vet and test the Go tool
	$(GO) -C tools vet ./...
	$(GO) -C tools test ./...

.PHONY: fmt
fmt: ## Format Go sources
	$(GO) -C tools fmt ./...

.PHONY: clean
clean: ## Remove build output
	rm -rf public resources .hugo_build.lock resume.json resume.pdf .pdfbuild
