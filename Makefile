.PHONY: all build clean test install run fmt lint vet

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golint
GOVET=$(GOCMD) vet

# Binary names
BINARY_NAME=claude
BINARY_LINUX=$(BINARY_NAME)-linux
BINARY_DARWIN=$(BINARY_NAME)-darwin
BINARY_WINDOWS=$(BINARY_NAME).exe

# Build directory
BUILD_DIR=bin

# Version info
VERSION?=1.0.0
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Linker flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.GitCommit=$(GIT_COMMIT) -X 'main.BuildDate=$(BUILD_TIME)'"

all: clean deps test build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/claude
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_LINUX) ./cmd/claude

build-darwin:
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_DARWIN)-amd64 ./cmd/claude
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_DARWIN)-arm64 ./cmd/claude

build-windows:
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_WINDOWS) ./cmd/claude

build-all: build-linux build-darwin build-windows
	@echo "All builds complete!"

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME) $(BINARY_LINUX) $(BINARY_DARWIN) $(BINARY_WINDOWS)

test:
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "Tests complete"

test-coverage: test
	$(GOCMD) tool cover -html=coverage.out

deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

install:
	@echo "Installing..."
	$(GOCMD) install ./cmd/claude

run:
	$(GOBUILD) -o $(BINARY_NAME) ./cmd/claude
	./$(BINARY_NAME)

fmt:
	@echo "Formatting code..."
	$(GOFMT) -w -s .
	@echo "Format complete"

lint:
	@echo "Linting..."
	$(GOVET) ./...
	@which $(GOLINT) > /dev/null || go install golang.org/x/lint/golint@latest
	$(GOLINT) ./...

vet:
	@echo "Running go vet..."
	$(GOVET) ./...

docker-build:
	@echo "Building Docker image..."
	docker build -t claude-code-go:$(VERSION) .

docker-run:
	docker run -it --rm claude-code-go:$(VERSION)

release: clean deps test build-all
	@echo "Creating release..."
	@mkdir -p release
	@cp $(BUILD_DIR)/* release/
	@tar -czf release/claude-code-go-$(VERSION)-linux-amd64.tar.gz -C release $(BINARY_LINUX)
	@tar -czf release/claude-code-go-$(VERSION)-darwin-amd64.tar.gz -C release $(BINARY_DARWIN)-amd64
	@tar -czf release/claude-code-go-$(VERSION)-darwin-arm64.tar.gz -C release $(BINARY_DARWIN)-arm64
	@zip -j release/claude-code-go-$(VERSION)-windows-amd64.zip $(BUILD_DIR)/$(BINARY_WINDOWS)
	@echo "Release packages created in release/"

help:
	@echo "Available targets:"
	@echo "  all           - Clean, install deps, test, and build"
	@echo "  build         - Build the binary for current OS"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-darwin  - Build for macOS (amd64 and arm64)"
	@echo "  build-windows - Build for Windows"
	@echo "  build-all     - Build for all platforms"
	@echo "  clean         - Remove build artifacts"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  deps          - Install dependencies"
	@echo "  install       - Install binary to GOPATH"
	@echo "  run           - Build and run"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  vet           - Run go vet"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  release       - Create release packages"
