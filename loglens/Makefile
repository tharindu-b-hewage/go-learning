.PHONY=fmt vet test build check
fmt:
	echo $(gofmt -l .)
vet:
	go vet ./...
test:
	go test -cover -race ./...
build:
	go build ./cmd/loglens
check: fmt vet test build
