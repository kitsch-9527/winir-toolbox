GO ?= go
GOOS ?= windows
GOARCH ?= 386

GOFILES := $(shell find cmd internal test scripts -name '*.go' 2>/dev/null)

.PHONY: all fmt fmt-check vet build test test-compile check samples clean

all: check

fmt:
	gofmt -w $(GOFILES)

fmt-check:
	@out="$$(gofmt -l $(GOFILES))"; \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) vet ./...

build:
	GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) build ./...

test-compile:
	GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) test -exec=/bin/true ./...

test:
	$(GO) test -p 1 ./... -count=1

check: fmt-check vet build test-compile

samples:
	powershell -ExecutionPolicy Bypass -NoProfile -File samples/scripts/compile.ps1 -Clean

clean:
	rm -rf build dist
	find samples/out -mindepth 1 ! -name .gitkeep -delete
