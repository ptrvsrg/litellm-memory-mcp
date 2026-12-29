GO ?= go
IMAGE ?= litellm-memory-mcp

.PHONY: fmt fmt-check lint test vet security build docker-build ci

fmt:
	$(GO)fmt -w cmd internal pkg

fmt-check:
	@test -z "$$($(GO)fmt -l cmd internal pkg)"

lint:
	golangci-lint run

test:
	$(GO) test -race -cover ./...

vet:
	$(GO) vet ./...

security:
	govulncheck ./...
	gosec -quiet ./...

build:
	CGO_ENABLED=0 GOOS=linux $(GO) build -trimpath -ldflags="-s -w" -o bin/litellm-memory-mcp ./cmd/server

docker-build:
	docker build -t $(IMAGE) .

ci:
	$(MAKE) fmt-check
	$(MAKE) lint
	$(GO) test -race -cover ./...
	$(GO) vet ./...
	$(GO) mod verify
