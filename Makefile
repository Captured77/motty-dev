# motty-dev Engineering Baseline
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X mottydev/internal/buildinfo.Version =$(VERSION)

.PHONY: fmt vet test test-race bench check build clean


fmt:
	gofmt -l -w .

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

bench:
	go test -bench=. -benchmem ./...

check: fmt vet test-race

build:
	go build -ldflags "$(LDFLAGS)" -o bin/mottydev ./cmd/mottydev

clean:
	rm -rf bin