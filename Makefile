.PHONY: init-config init tidy wire test run kill-port build build-linux docker-build docker-tag docker-push docker-release docker-login

APP_NAME := gin-kit
BIN_DIR := ./bin
MAIN_PKG := ./cmd
PORT ?= 9002

# Docker image settings
DOCKER_REGISTRY ?=
DOCKER_NAMESPACE ?=
DOCKER_IMAGE ?= $(APP_NAME)
DOCKER_TAG ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
PUSH_LATEST ?= 0

ifdef DOCKER_REGISTRY
ifdef DOCKER_NAMESPACE
FULL_IMAGE := $(DOCKER_REGISTRY)/$(DOCKER_NAMESPACE)/$(DOCKER_IMAGE)
else
FULL_IMAGE := $(DOCKER_REGISTRY)/$(DOCKER_IMAGE)
endif
else
FULL_IMAGE := $(DOCKER_IMAGE)
endif

# Copy example config to configs/config.yaml (overwrites if present).
.PHONY: init-config
init-config:
ifeq ($(OS),Windows_NT)
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/init-config.ps1
else
	cp configs/config.yaml.example configs/config.yaml
endif

# Install local tooling and write the default config.
.PHONY: init
init: init-config
	go install github.com/google/wire/cmd/wire@latest

.PHONY: tidy
tidy:
	go mod tidy

# Regenerate dependency injection code.
.PHONY: wire
wire:
	go generate ./cmd

.PHONY: test
test:
	go test ./...

.PHONY: run
run:
	go run $(MAIN_PKG)

# Kill the process listening on PORT (default 9002).
.PHONY: kill-port
kill-port:
ifeq ($(OS),Windows_NT)
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/kill-port.ps1 -Port $(PORT)
else
	@pids=$$(lsof -ti:$(PORT) 2>/dev/null); \
	if [ -n "$$pids" ]; then echo "Killing PIDs on port $(PORT): $$pids"; echo "$$pids" | xargs kill -9; \
	else echo "No process listening on port $(PORT)"; fi
endif

.PHONY: build
build:
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME).exe $(MAIN_PKG)

.PHONY: build-linux
build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PKG)

.PHONY: docker-build
docker-build:
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -f Dockerfile .

.PHONY: docker-tag
docker-tag:
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(FULL_IMAGE):$(DOCKER_TAG)
ifeq ($(PUSH_LATEST),1)
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(FULL_IMAGE):latest
endif

.PHONY: docker-push
docker-push:
	docker push $(FULL_IMAGE):$(DOCKER_TAG)
ifeq ($(PUSH_LATEST),1)
	docker push $(FULL_IMAGE):latest
endif

.PHONY: docker-release
docker-release: docker-build docker-tag docker-push

.PHONY: docker-login
docker-login:
ifdef DOCKER_REGISTRY
	docker login $(DOCKER_REGISTRY)
else
	@echo "DOCKER_REGISTRY is empty. Example: make docker-login DOCKER_REGISTRY=registry.example.com"
endif
