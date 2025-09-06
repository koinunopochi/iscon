BIN := bin/nginx-ltsv
PKG := ./cmd/nginx-ltsv
GOCACHE := $(CURDIR)/.gocache

.PHONY: build run install fmt clean

build:
	GO111MODULE=on GOCACHE=$(GOCACHE) go build -o $(BIN) $(PKG)

run: build
	$(BIN) --help || true

install:
	GO111MODULE=on GOCACHE=$(GOCACHE) go install $(PKG)

fmt:
	GOCACHE=$(GOCACHE) go fmt ./...

clean:
	rm -rf bin .gocache
