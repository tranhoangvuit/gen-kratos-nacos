.PHONY: init proto build run docker-up docker-down docker-up-dev docker-down-dev clean

# Install protoc plugins
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install github.com/dubbogo/protoc-gen-go-triple/v3@v3.0.3

# Generate protobuf code
proto:
	protoc --proto_path=./api \
		--go_out=paths=source_relative:./api \
		--go-triple_out=paths=source_relative:./api \
		greeter/v1/greeter.proto

# Build the binary
build:
	go build -o bin/server ./cmd/server

# Run locally
run:
	go run ./cmd/server

# Docker Compose (production)
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

# Docker Compose (dev with hot-reload)
docker-up-dev:
	docker compose -f docker-compose.yaml -f docker-compose.dev.yaml up --build -d

docker-down-dev:
	docker compose -f docker-compose.yaml -f docker-compose.dev.yaml down

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/
