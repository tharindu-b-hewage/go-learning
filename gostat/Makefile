.PHONY: build test fmt vet check
build:
	go build -o bin/gostat ./cmd/gostat
test:
	go test -cover ./...
fmt:
	gofmt -w .
vet:
	go vet ./...
check: fmt vet test
