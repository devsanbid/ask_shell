PREFIX  ?= $(HOME)/.local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X ask/internal/version.Version=$(VERSION)

.PHONY: build test install clean fmt

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/ask ./cmd/ask

test:
	go test ./...

fmt:
	gofmt -w .

install: build
	mkdir -p "$(PREFIX)/bin"
	install -m 755 bin/ask "$(PREFIX)/bin/ask"

clean:
	rm -rf bin
