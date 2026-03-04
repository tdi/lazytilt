VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.date=$(DATE)

.PHONY: build install clean

build:
	go build -ldflags "$(LDFLAGS)" -o lazytilt .

install:
	go install -ldflags "$(LDFLAGS)" .

clean:
	rm -f lazytilt
