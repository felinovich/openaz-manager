.PHONY: install test check build clean

WAILS_VERSION := v2.10.2
GO_TOOLCHAIN := go1.25.8

install:
	@go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION)
	@npm --prefix frontend ci

check:
	@npm --prefix frontend run check
	@npm --prefix frontend test
	@go test ./...
	@go vet ./...

build:
	@npm --prefix frontend run build
	@GOTOOLCHAIN=$(GO_TOOLCHAIN) wails build

test:
	@go test ./...
	@npm --prefix frontend test

clean:
	@rm -rf build/bin frontend/build frontend/.svelte-kit
