.PHONY=fmt vet test build check
fmt:
	echo $(gofmt -l .)
vet:
	go vet ./...
test:
	go test -race -cover ./...
build:
	go build ./cmd/app
check: fmt vet test build
