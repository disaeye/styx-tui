.PHONY: all build test lint clean

all: build

build:
	go build -trimpath -ldflags="-s -w" -o bin/styx ./cmd/styx

test:
	go test -v -race ./...

lint:
	@echo "Running go vet..."
	go vet ./...

clean:
	rm -rf bin/
