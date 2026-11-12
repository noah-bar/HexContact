BINARY := bin/api
MAIN   := ./cmd/api

# Cible du build Linux, surchargeable : make build-linux GOARCH=arm64
GOARCH ?= amd64

.PHONY: build run build-linux test vet fmt clean

build:
	go build -o $(BINARY) $(MAIN)

run:
	go run $(MAIN)

build-linux:
	GOOS=linux GOARCH=$(GOARCH) CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY)-linux-$(GOARCH) $(MAIN)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin
