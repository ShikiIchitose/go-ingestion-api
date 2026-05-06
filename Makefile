.PHONY: fmt test run tidy

fmt:
	gofmt -w ./cmd ./internal

test:
	go test ./...

run:
	go run ./cmd/server

tidy:
	go mod tidy
