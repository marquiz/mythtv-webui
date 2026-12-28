# Every check in CI runs one of these targets, so it also runs locally.

GO ?= go
NPM ?= npm
BACKEND_URL ?= http://localhost:6544
IMAGE ?= ghcr.io/marquiz/mythtv-guide
TAG ?= dev

.PHONY: build go web web-deps test go-test web-test check go-check fmt-check vet \
	web-check generate generate-check chart-docs chart-check \
	dev e2e e2e-docker image clean

# The same image as in .github/workflows/check.yaml.
PLAYWRIGHT_IMAGE ?= mcr.microsoft.com/playwright:v1.66.1-noble@sha256:6e51ecafc37cbc4a35e851b5610767561f89e7f0de7d2e91032b74a24f854199

CHART := charts/mythtv-guide
# Versions are in tools/go.mod, apart from the server's own dependencies.
HELM ?= $(GO) tool -modfile=tools/go.mod helm
HELM_DOCS ?= $(GO) tool -modfile=tools/go.mod helm-docs

## build: build the SPA and the server binary (bin/mythtv-guide)
build: web go

go:
	CGO_ENABLED=0 $(GO) build -o bin/mythtv-guide ./cmd/mythtv-guide

web: web-deps
	$(NPM) --prefix web run build

web-deps: web/node_modules/.package-lock.json

web/node_modules/.package-lock.json: web/package.json web/package-lock.json
	$(NPM) --prefix web ci

## test: run the Go and Vitest unit tests
test: go-test web-test

go-test:
	$(GO) test -race ./...

web-test: web-deps
	$(NPM) --prefix web test

## check: everything CI checks
check: go-check web-check web-test web generate-check chart-check

go-check: fmt-check vet go-test

fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

web-check: web-deps
	$(NPM) --prefix web run check

## e2e: run the Playwright tests against the server in replay mode
e2e: build
	cd web && npx playwright test $(E2E_ARGS)

## e2e-docker: the same in the Playwright image, which has the browsers' system libraries
e2e-docker: build
	docker run --rm --ipc=host -u $$(id -u):$$(id -g) -e HOME=/tmp -e CI \
		-v $(CURDIR):/work -w /work/web $(PLAYWRIGHT_IMAGE) npx playwright test $(E2E_ARGS)

## generate: regenerate web/src/lib/api.gen.ts from the Go app types
generate:
	$(GO) tool tygo generate

generate-check: generate
	@git diff --exit-code -- web/src/lib/api.gen.ts || \
		{ echo "web/src/lib/api.gen.ts is out of date: run make generate"; exit 1; }

## chart-docs: regenerate the Helm chart's README.md from its values.yaml
chart-docs:
	$(HELM_DOCS) --chart-search-root $(CHART)

chart-check: chart-docs
	@git diff --exit-code -- $(CHART)/README.md || \
		{ echo "$(CHART)/README.md is out of date: run make chart-docs"; exit 1; }
	$(HELM) lint --strict $(CHART) --set backendURL=http://mythtv:6544
	$(HELM) template test $(CHART) --set backendURL=http://mythtv:6544 > /dev/null
	$(HELM) template test $(CHART) --set backendURL=http://mythtv:6544 \
		--set oidc.issuerURL=https://idp.example/,oidc.clientID=guide,oidc.existingSecret=oidc \
		--set oidc.redirectURL=https://guide.example/auth/callback > /dev/null
	$(HELM) template test $(CHART) --set backendURL=http://mythtv:6544 \
		--set networkPolicy.enabled=true,networkPolicy.egress[0].ports[0].port=6544 > /dev/null

## dev: run the server against BACKEND_URL (read-only) and the Vite dev server
dev: web-deps
	@trap 'kill 0' EXIT; \
	BACKEND_URL=$(BACKEND_URL) LISTEN_ADDR=localhost:8080 $(GO) run ./cmd/mythtv-guide & \
	$(NPM) --prefix web run dev -- --host

## image: build the container image
image:
	docker build -t $(IMAGE):$(TAG) .

clean:
	rm -rf bin web/dist/spa
