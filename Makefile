.PHONY: build test lint
build:
	go build -trimpath -o videorate .
test:
	go test -race -cover ./...
lint:
	go vet ./...
	test -z "$$(gofmt -l .)"
