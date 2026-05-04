# Makefile for blood-bank-queue

.PHONY: build test run-simulate run-buffer clean install lint vet

# Build the binary
build:
	go build -o blood-bank-queue .

# Build for distribution
dist:
	GOOS=linux GOARCH=amd64 go build -o blood-bank-queue-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -o blood-bank-queue-windows-amd64.exe .
	GOOS=darwin GOARCH=amd64 go build -o blood-bank-queue-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o blood-bank-queue-darwin-arm64 .

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run specific simulate command example
run-simulate:
	go run . simulate --arrival-rate 4 --service-rate 1 --servers 3 --hours 8

# Run specific buffer command example
run-buffer:
	go run . buffer --lambda 4 --mu 1 --servers 3 --inventory-file data/sample_inventory.json

# Run inventory list command
run-inventory:
	go run . inventory list

# Run sensitivity analysis
run-sensitivity:
	go run . sensitivity --lambda-min 2 --lambda-max 6 --servers 2 --servers-max 5

# Run data stats
run-data:
	go run . data stats --input-dir data/

# Install to GOPATH
install:
	go install .

# Lint code (requires golangci-lint)
lint:
	golangci-lint run ./...

# Vet code
vet:
	go vet ./...

# Format code
fmt:
	go fmt ./...

# Tidy dependencies
tidy:
	go mod tidy

# Generate shell completion script
completion:
	@echo "Generating completion script..."
	@mkdir -p scripts
	go run . completion bash > scripts/bash_complete.sh
	go run . completion zsh > scripts/zsh_complete.sh
	@echo "Completion scripts generated in scripts/"

# Clean build artifacts
clean:
	rm -f blood-bank-queue
	rm -f blood-bank-queue-*
	rm -f coverage.out coverage.html
	rm -f *.log
	rm -rf __pycache__
	rm -rf .pytest_cache

# Show help
help:
	@echo "Available targets:"
	@echo "  build          - Build the blood-bank-queue binary"
	@echo "  dist           - Build for multiple platforms (linux, windows, darwin)"
	@echo "  test           - Run all tests"
	@echo "  test-cover     - Run tests with coverage report"
	@echo "  run-simulate   - Run simulate command example"
	@echo "  run-buffer     - Run buffer command example"
	@echo "  run-inventory  - Run inventory list command"
	@echo "  run-sensitivity - Run sensitivity analysis"
	@echo "  run-data       - Run data stats command"
	@echo "  install        - Install to GOPATH"
	@echo "  lint           - Run golangci-lint"
	@echo "  vet            - Run go vet"
	@echo "  fmt            - Format code"
	@echo "  tidy           - Tidy dependencies"
	@echo "  completion     - Generate shell completion scripts"
	@echo "  clean          - Clean build artifacts"
	@echo "  help           - Show this help"