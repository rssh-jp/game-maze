.PHONY: build test run run-png

ALGO ?= randomwalk
OUT  ?=
W    ?= 40
H    ?= 40

build:
	cd server && go build ./...

test:
	cd server && go test ./...

run:
	cd server && go run main.go -algo $(ALGO) -w $(W) -h $(H) $(if $(OUT),-out ../$(OUT))

run-png:
	cd server && go run main.go -algo $(ALGO) -w $(W) -h $(H) -out ../$(or $(OUT),maze.png)
