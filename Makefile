APP ?= macroknob
CMD ?= ./cmd/macroknob
BUILD_DIR ?= build
GO ?= go
HOST_CGO_ENABLED ?= 1
CROSS_CGO_ENABLED ?= 0
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS ?= -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)
BUILD_FLAGS ?= -trimpath -buildvcs=false

.DEFAULT_GOAL := help

.PHONY: help check-go check-module check-entry check build test tidy clean
.PHONY: build-linux build-windows build-raspi build-raspi64 build-all

help:
	@echo "Targets disponibles:"
	@echo "  make build          Compila para el sistema actual"
	@echo "  make build-linux    Compila Linux amd64"
	@echo "  make build-windows  Compila Windows amd64"
	@echo "  make build-raspi    Compila Raspberry Pi OS 32-bit armv7"
	@echo "  make build-raspi64  Compila Raspberry Pi OS 64-bit arm64"
	@echo "  make build-all      Compila Linux, Windows y Raspberry Pi"
	@echo "  make test           Ejecuta go test ./..."
	@echo "  make tidy           Ejecuta go mod tidy"
	@echo "  make clean          Borra $(BUILD_DIR)"
	@echo ""
	@echo "Variables: APP=$(APP) CMD=$(CMD) BUILD_DIR=$(BUILD_DIR) HOST_CGO_ENABLED=$(HOST_CGO_ENABLED) CROSS_CGO_ENABLED=$(CROSS_CGO_ENABLED)"

check-go:
	@command -v $(GO) >/dev/null 2>&1 || { echo "No se encontro '$(GO)' en PATH."; exit 1; }

check-module:
	@test -f go.mod || { echo "Falta go.mod. Crea el modulo Go antes de compilar, por ejemplo: go mod init github.com/soyunomas/macroknob"; exit 1; }

check-entry:
	@test -d $(CMD) || { echo "Falta $(CMD). Crea el punto de entrada cmd/macroknob/main.go antes de compilar."; exit 1; }

check: check-go check-module check-entry

build: check
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(HOST_CGO_ENABLED) $(GO) build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP) $(CMD)

build-linux: check
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CROSS_CGO_ENABLED) GOOS=linux GOARCH=amd64 $(GO) build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP)-linux-amd64 $(CMD)

build-windows: check
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CROSS_CGO_ENABLED) GOOS=windows GOARCH=amd64 $(GO) build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP)-windows-amd64.exe $(CMD)

build-raspi: check
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CROSS_CGO_ENABLED) GOOS=linux GOARCH=arm GOARM=7 $(GO) build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP)-linux-armv7 $(CMD)

build-raspi64: check
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CROSS_CGO_ENABLED) GOOS=linux GOARCH=arm64 $(GO) build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP)-linux-arm64 $(CMD)

build-all: build-linux build-windows build-raspi build-raspi64

test: check-go check-module
	$(GO) test ./...

tidy: check-go check-module
	$(GO) mod tidy

clean:
	rm -rf $(BUILD_DIR)
