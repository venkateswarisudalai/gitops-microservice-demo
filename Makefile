# Developer-facing entrypoints. Run `make help` to list targets.

IMAGE   ?= ghcr.io/venkateswarisudalai/gitops-microservice-demo
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

.PHONY: tidy
tidy: ## Sync go.mod/go.sum
	go mod tidy

.PHONY: test
test: ## Run unit tests with race detector + coverage
	go test -race -coverprofile=coverage.out ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: build
build: ## Build the binary into ./server
	go build -ldflags "$(LDFLAGS)" -o server .

.PHONY: run
run: ## Run the service locally on :8080
	go run -ldflags "$(LDFLAGS)" .

.PHONY: docker-build
docker-build: ## Build the container image
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) -t $(IMAGE):$(VERSION) .

.PHONY: helm-lint
helm-lint: ## Lint and render the Helm chart
	helm lint deploy/helm/app
	helm template demo deploy/helm/app >/dev/null && echo "helm template OK"

.PHONY: clean
clean: ## Remove build artifacts
	rm -f server coverage.out
