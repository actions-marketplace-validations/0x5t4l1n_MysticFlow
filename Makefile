.PHONY: check generate

check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

generate:
	go run .
	go run . --validate assets/mysticflow.svg
	go run . --validate assets/mysticflow-static.svg
