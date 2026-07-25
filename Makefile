.PHONY: run swagger fmt test

run:
	go run cmd/main.go

swagger:
	swag init -g cmd/main.go -o docs

fmt:
	go fmt ./...

test:
	go test ./...