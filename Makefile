# Origin: nodelogicau/episodes-cli Makefile @ 93ae1917f4db (binary renamed; no version stamp or bundle yet)
BINARY := technes
DIST   := dist

export CGO_ENABLED := 0

.PHONY: all build test fmt vet lint tidy cross clean

all: build

build:
	go build -trimpath -o $(DIST)/$(BINARY) ./cmd/technes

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
		GOOS=$$os GOARCH=$$arch go build -trimpath -o $$out ./cmd/technes || exit 1; \
	done

clean:
	rm -rf $(DIST)
