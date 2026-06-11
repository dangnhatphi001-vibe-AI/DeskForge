.PHONY: build build-fast build-race test test-race test-cover lint run deb smoke clean fmt vet bench

# Build flags for smaller, faster binaries
LDFLAGS := -s -w

# Default: optimized build
build: fmt vet
	go build -ldflags="$(LDFLAGS)" -trimpath -o build/deskforge ./cmd/deskforge
	go build -ldflags="$(LDFLAGS)" -trimpath -o build/deskforge-gui ./cmd/deskforge-gui
	@ls -lh build/

# Fast build (no lint, for iteration)
build-fast:
	go build -o build/deskforge ./cmd/deskforge
	go build -o build/deskforge-gui ./cmd/deskforge-gui

# Build with race detector (for debugging)
build-race:
	go build -race -o build/deskforge ./cmd/deskforge
	go build -race -o build/deskforge-gui ./cmd/deskforge-gui

test:
	go test ./...

test-race:
	go test -race ./...

test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	@echo ""
	@echo "Open HTML report: go tool cover -html=coverage.out"

test-bench:
	go test -bench=. -benchmem ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		go fmt ./...; \
		go vet ./...; \
	fi

fmt:
	@gofmt -l . | head -20
	@go fmt ./...

vet:
	go vet ./...

run:
	go run ./cmd/deskforge

deb:
	VERSION=$$(cat VERSION 2>/dev/null || echo "0.3.0") scripts/package-deb.sh

smoke:
	scripts/smoke-test.sh

clean:
	rm -rf build/
	rm -f coverage.out

# Full CI pipeline (what CI runs)
ci: fmt vet test build
	@echo "=== CI PASSED ==="

# Development workflow: format, test, build
dev: fmt test build-fast
	@echo "=== DEV BUILD DONE ==="
