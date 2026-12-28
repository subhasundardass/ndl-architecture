 .PHONY: test build fmt vet lint

test:
	go test ./...

build:
	go build ./cmd/ndl ./cmd/ndlc ./cmd/ndlfmt

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...
