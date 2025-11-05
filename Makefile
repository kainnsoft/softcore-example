APP_NAME ?= softcore
DOCKER_BUILD_OPTIONS ?= --network=host
IMAGE_NAME ?= ${APP_NAME}

LOCAL_BIN:=$(CURDIR)/bin
GOIMPORTS_BIN:=$(LOCAL_BIN)/goimports

LDFLAGS:=-X 'gitlab-vv.*******/auto/uz/${APP_NAME}/app.Name=${APP_NAME}'

GO_VERSION:=$(shell go version)
GO_VERSION_SHORT:=$(shell echo $(GO_VERSION) | sed -E 's/.* go(.*) .*/\1/g')
GOLANGCI-LINT:=github.com/golangci/golangci-lint/cmd/golangci-lint@v1.63.4
GOLANGCI-LINT-LOCAL:=golangci-lint
MOCKGEN := github.com/vektra/mockery/v2@v2.42.2
MOCKS := mocks

ifneq ("1.18","$(shell printf "$(GO_VERSION_SHORT)\n1.18" | sort -V | head -1)")
$(error NEED GO VERSION >= 1.18. Found: $(GO_VERSION_SHORT))
endif

.PHONY: all lint-local lint build run run-local run-unit-tests test test-coverage mocks install-tools

help:
	@echo "Available targets:\n"
	@grep -A 1 '^#' $(MAKEFILE_LIST) | awk '/^#/{getline nextline; split(nextline, arr, ":"); printf "\033[\t36m%-40s\033[0m %s\n", arr[1], substr($$0, 3)}'
	@echo "\n"

# Run linter locally
lint-local:
	$(GOLANGCI-LINT-LOCAL) run -v ./...

# Run linter
lint:
	go run $(GOLANGCI-LINT) run  --out-format=junit-xml --timeout 5m > gl-linter-report.xml

# Build service binary
build:
	$(info Building service...)
	go build -ldflags "$(LDFLAGS)" -o $(LOCAL_BIN)/api ./cmd

# Run service
run:
	$(info Running...)
	$(BUILD_ENVPARMS) go run -ldflags "$(LDFLAGS)" ./cmd

# Run service locally with config from .env.local.yaml
run-local:
	$(info Running...)
	export APP_CONF_PATH="./.env.local.yaml" && $(BUILD_ENVPARMS) go run -ldflags "$(LDFLAGS)" ./cmd

# Run unit tests
run-unit-tests:
	gotestsum

# Run all tests
test:
	gotestsum

# Get total coverage
test-coverage:
	go test -cover ./...

mocks: clean-mocks
	go run $(MOCKGEN) --dir ./internal --all --output $(MOCKS) --with-expecter --keeptree --case snake

clean-mocks:
	rm -rf $(MOCKS)

# Install tools from tools.go
install-tools:
	@echo Installing tools from tools.go	
	@cat tools.go | grep _ | awk -F'"' '{print $$2}' | xargs -tI % go install %
