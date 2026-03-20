VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY = any
LDFLAGS = -ldflags "-s -w -X main.version=$(VERSION)"
DIST = dist

.PHONY: build build-all release clean vet test

build:
	go build $(LDFLAGS) -o bin/$(BINARY) ./cmd/any

vet:
	go vet ./...

test:
	go test ./...

build-all: clean
	@mkdir -p $(DIST)
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-linux-amd64   ./cmd/any
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-linux-arm64   ./cmd/any
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-darwin-amd64  ./cmd/any
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-darwin-arm64  ./cmd/any
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/$(BINARY)-windows-amd64.exe ./cmd/any

release: build-all
	@echo "Binaries in $(DIST)/"
	@ls -lh $(DIST)/

clean:
	rm -rf bin/ $(DIST)/
