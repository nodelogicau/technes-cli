# Origin: nodelogicau/episodes-cli Makefile @ 93ae1917f4db (binary and module renamed)
BINARY  := technes
MODULE  := github.com/nodelogicau/technes-cli
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X $(MODULE)/internal/cli.version=$(VERSION)
DIST    := dist

export CGO_ENABLED := 0

.PHONY: all build test fmt vet lint tidy cross bundle clean

all: build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$(BINARY) ./cmd/technes

test:
	go test ./... -count=1

fmt:
	gofmt -l -w .

vet:
	go vet ./...

lint: vet
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || echo "golangci-lint not installed; ran go vet only"

tidy:
	go mod tidy

PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64
cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; \
		[ "$$os" = "windows" ] && ext=".exe"; \
		out=$(DIST)/$(BINARY)_$${os}_$${arch}$$ext; \
		echo "  $$out"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' -o $$out ./cmd/technes || exit 1; \
	done

# Claude Desktop extension (.mcpb). Its binaries are built in a directory of their
# own, so that ones a GoReleaser run left in $(DIST) can't be packed instead.
bundle:
	$(MAKE) cross DIST=$(DIST)/cross VERSION=$(VERSION)
	sh scripts/build-bundle.sh $(VERSION) $(DIST) $(DIST)/cross

clean:
	rm -rf $(DIST)
