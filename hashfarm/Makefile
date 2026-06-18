.PHONY=fmt vet test build check
fmt:
	echo $(gofmt -l .)
vet:
	go vet ./...
test:
	go test -cover -race ./... -v
build:
	go build ./...
check: fmt vet test build
