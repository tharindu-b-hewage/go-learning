.PHONY = fmt vet test build

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test -cover ./...

build:
	go build ./...

check: fmt vet test
