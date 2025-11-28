server:
	go run cmd/server/main.go

cluster:
	go run cmd/cluster/main.go --nodes 3 --keys 1000

test-hashring:
	go test -v ./internal/hashring

test-client:
	go test -v ./internal/client

test-all:
	go test -v ./internal/...

