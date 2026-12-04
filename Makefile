APP := SAIL
VERSION ?= 0.0.1
OUTPUT_DIR ?= $(HOME)/Dustbin
APP_PATH := $(OUTPUT_DIR)/$(APP).app

.PHONY: all build run dev doctor test clean release

all: build

build:
	wails build
	@test -d build/bin/$(APP).app
	@mkdir -p "$(OUTPUT_DIR)"
	@rm -rf "$(APP_PATH).new"
	@ditto "build/bin/$(APP).app" "$(APP_PATH).new"
	@rm -rf "$(APP_PATH).previous"
	@if test -d "$(APP_PATH)"; then mv "$(APP_PATH)" "$(APP_PATH).previous"; fi
	@mv "$(APP_PATH).new" "$(APP_PATH)"
	@rm -rf "$(APP_PATH).previous"
	@echo "Built $(APP_PATH)"

run: build
	open "$(APP_PATH)"

dev:
	wails dev

doctor:
	@command -v go
	@command -v node
	@command -v npm
	@command -v wails
	@command -v codex
	@xcode-select -p
	@echo "Dependencies found"

test:
	go test ./...
	npm --prefix frontend run build

clean:
	@rm -rf build/bin frontend/dist

release: build
	@ditto -c -k --sequesterRsrc --keepParent "$(APP_PATH)" "$(OUTPUT_DIR)/$(APP)-$(VERSION)-macOS.zip"
	@echo "Created $(OUTPUT_DIR)/$(APP)-$(VERSION)-macOS.zip"
