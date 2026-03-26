.PHONY: build test clean

BINARY_NAME=minicomposeneo

build:
	go build -o bin/$(BINARY_NAME) ./cmd/minicomposeneo

test:
	go test -v ./...

clean:
	rm -rf bin/