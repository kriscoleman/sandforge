# Sandforge — one-command control plane + closed-loop validation.
# `make e2e` is the headline: stand it up and run the whole loop, validating every AC (goal.md).

BIN := bin/sandforge
GO  ?= go

.PHONY: all build vet ci-image e2e e2e-fast init status down reset clean

all: build

build: ## Compile the sandforge CLI
	$(GO) build -o $(BIN) ./cmd/sandforge

vet:
	$(GO) vet ./...

ci-image: ## Build the warm CI job image (Go+Node, /var/run fix for Docker 29+)
	docker build -t sandforge/ci:ubuntu-22.04 deploy/ci-image

e2e: build ci-image ## THE single command: stand up Sandforge and run the full closed loop
	./$(BIN) e2e

e2e-fast: build ## Closed loop without Playwright UI criteria (SC-6/SC-7)
	./$(BIN) e2e --no-playwright

init: build ## Bring up the control plane only
	./$(BIN) init

status: build
	./$(BIN) status

down: build ## Tear down the control plane
	./$(BIN) down

reset: build ## Wipe instance state + credentials
	./$(BIN) reset

clean:
	rm -rf bin
