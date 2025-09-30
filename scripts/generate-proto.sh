#!/bin/bash

# Generate protobuf files
echo "Generating protobuf files..."

# Create proto directory if it doesn't exist
mkdir -p proto

# Generate Go code from protobuf
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/user.proto

echo "Protobuf files generated successfully!"
