.PHONY: build test install clean

# Build the binary
build:
	go build -o commitai ./cmd/commitai

# Install to /usr/local/bin
install: build
	sudo mv commitai /usr/local/bin/

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -f commitai coverage.out coverage.html
	go clean

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run ./...

# Run all checks
check: fmt test lint
