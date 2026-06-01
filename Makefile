GOOS ?= linux
GOARCH ?= amd64
CGO_ENABLED ?= 0

APP_NAME := ggci-$(GOOS)-$(GOARCH)
CMD_PATH := ./cmd/ggci
BIN_DIR := bin
BIN_PATH := $(BIN_DIR)/$(APP_NAME)

VERSION := $(shell git describe --tags --always --dirty)

.PHONY: build build-all clean version

build:
	mkdir -p $(BIN_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) go build \
		-ldflags "-X github.com/ajwalkiewicz/ggci/internal/app.version=$(VERSION)" \
		-o $(BIN_PATH) \
		$(CMD_PATH)
	@echo "Built $(APP_NAME) version $(VERSION) at $(BIN_PATH)"

build-all:
	$(MAKE) build GOOS=linux GOARCH=amd64
	$(MAKE) build GOOS=linux GOARCH=386
	$(MAKE) build GOOS=linux GOARCH=arm64
	$(MAKE) build GOOS=linux GOARCH=arm

test:
	go test -v ./...

version:
	@echo $(VERSION)

clean:
	rm -rf $(BIN_DIR)
