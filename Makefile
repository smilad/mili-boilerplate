.PHONY: build run test clean deps lint fmt

# Build the application
build:
	go build -o bin/clean-arch cmd/main.go

# Run the application
run:
	go run cmd/main.go

# Run CLI commands
cli:
	go run cmd/cli/main.go

# Run migration command
migrate:
	go run cmd/cli/main.go migrate

# Run server command
server:
	go run cmd/cli/main.go server

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f *.db

# Download dependencies
deps:
	go mod download
	go mod tidy

# Lint the code
lint:
	golangci-lint run

# Format the code
fmt:
	go fmt ./...

# Install dependencies
install-deps:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate protobuf files
proto:
	./scripts/generate-proto.sh

# Run with hot reload (requires air)
dev:
	air

# Build for production
build-prod:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/clean-arch cmd/main.go

# Docker build
docker-build:
	docker build -t clean-arch .

# Docker run
docker-run:
	docker run -p 8080:8080 clean-arch
