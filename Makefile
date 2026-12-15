APP := lnxforge
VERSION ?= dev

.PHONY: build test vet fmt check clean

build:
	mkdir -p dist
	go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o dist/$(APP) ./cmd/$(APP)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -type f)

check: fmt vet test

clean:
	rm -rf dist build
