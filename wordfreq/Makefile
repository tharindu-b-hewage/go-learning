.PHONY = build test fmt vet test

build:
	go build -o bin/wordfreq ./cmd/wordfreq

test:
	go test -cover ./...

fmt:
	gofmt -w .	
vet:
	go vet ./...
check: fmt vet test
