.PHONY: build test run

build:
	cd server && go build ./...

test:
	cd server && go test ./...

run:
	cd server && go run main.go
