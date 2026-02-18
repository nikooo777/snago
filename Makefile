BINARY = bin/snago
YEAR_MONTH = $(shell date +%Y%m)
LAST_TAG = $(shell git tag -l "v1.$(YEAR_MONTH).*" --sort=-v:refname | head -1)
NEXT_PATCH = $(if $(LAST_TAG),$(shell echo $$(( $(subst .,,$(suffix $(LAST_TAG))) + 1 ))),0)
NEXT_VERSION = v1.$(YEAR_MONTH).$(NEXT_PATCH)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo v1.$(YEAR_MONTH).0-dev)

.PHONY: build clean tag lint

build:
	mkdir -p $(dir $(BINARY))
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY)

tag:
	git tag $(NEXT_VERSION)
	@echo "Tagged $(NEXT_VERSION)"

lint:
	golangci-lint run --config .golangci.yml ./...

clean:
	rm -f $(BINARY)
