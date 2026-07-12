# Makefile for the iiot-platform Go module.
#
# Every binary under cmd/ is picked up automatically, so adding a new
# service (e.g. cmd/sensor-simulator) requires no changes here.

BIN_DIR  := bin
CMD_DIR  := cmd
CMDS     := $(notdir $(wildcard $(CMD_DIR)/*))

COMPOSE  := docker compose

.PHONY: all build vet test test-race lint fmt tidy clean help $(CMDS) \
	up down restart logs ps compose-build

all: build

## Build every cmd/* binary into bin/
build: $(CMDS)

$(CMDS):
	@echo "==> building $@"
	@go build -o $(BIN_DIR)/$@ ./$(CMD_DIR)/$@

## Run go vet across the module
vet:
	go vet ./...

## Run the test suite
test:
	go test ./...

## Run the test suite with the race detector and coverage report
test-race:
	go test -race -cover ./...

## Check formatting (fails if any file is not gofmt'ed)
fmt:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "these files need gofmt:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

## Tidy go.mod/go.sum
tidy:
	go mod tidy

## Remove build artifacts
clean:
	rm -rf $(BIN_DIR)

## Run everything CI runs
ci: fmt vet test build

## Build docker images for all services in docker-compose.yml
compose-build:
	$(COMPOSE) build

## Start all services (add s=<service> to start just one, e.g. make up s=heartbeat)
up:
	$(COMPOSE) up -d --build $(s)

## Stop and remove all services
down:
	$(COMPOSE) down

## Restart all services
restart: down up

## Tail logs (add s=<service> to scope to one, e.g. make logs s=heartbeat)
logs:
	$(COMPOSE) logs -f $(s)

## Show status of running services
ps:
	$(COMPOSE) ps

help:
	@echo "Available targets: build, vet, test, test-race, fmt, tidy, clean, ci"
	@echo "Docker compose targets: compose-build, up, down, restart, logs, ps"
	@echo "Discovered cmd/ binaries: $(CMDS)"
