.PHONY: fmt vet lint test build

fmt:
	gofmt -l -w .

vet:
	go vet ./...

lint:
	golangci-lint run

test:
	go test ./...

build:
	go build ./...

check: fmt vet lint test