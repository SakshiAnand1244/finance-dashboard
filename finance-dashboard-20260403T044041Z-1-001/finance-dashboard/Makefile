.PHONY: build run test clean tidy docker-up docker-down lint

APP_NAME=finance-dashboard
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v ./...

clean:
	rm -rf $(BUILD_DIR)

tidy:
	go mod tidy

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

lint:
	golangci-lint run ./...
