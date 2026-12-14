.PHONY: build fmt vet test check

build:
	mkdir -p bin
	go build -o bin/nexuslog ./cmd/nexuslog

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test -v -race -count=1 ./...

check: build vet test
