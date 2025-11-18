server:
	go run cmd/server/main.go

test-hashring:
	go test -v ./internal/hashring

test-all:
	go test -v ./internal/...