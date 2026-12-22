.PHONY: install test tidy

install:
	@echo "Downloading Go modules..."
	@go mod download

test:
	@echo "Running package tests..."
	@go test -v -cover ./...

tidy:
	@echo "Syncronizing dependencies..."
	@go mod tidy