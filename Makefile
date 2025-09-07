.PHONY: run build run-build clean

run:
	@go run cmd/main.go

build:
	@go build -o bin/main cmd/main.go

run-build: build
	@./bin/main

clean:
	@rm -f bin/main

test:
	@go test ./...