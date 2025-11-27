server:
	go run cmd/server/main.go

test-hashring:
	go test -v ./internal/hashring

test-client:
	go test -v ./internal/client

test-all:
	go test -v ./internal/...