.PHONY: build run test test-race lint clean install watch

BINARY := gonfig
EXAMPLE := ./config/example.toml

## build: compile the binary
build:
	go build -o bin/$(BINARY) ./main.go

## install: install to $GOPATH/bin
install:
	go install ./...

## run: build and run get on the example config
run: build
	./bin/$(BINARY) get $(EXAMPLE)

## test: run all tests
test:
	go test ./... -v -count=1

## test-race: run tests with the race detector enabled
## This catches data races in the watcher debounce logic.
## Always run this before committing concurrent code.
test-race:
	go test -race ./... -v -count=1

## lint: run go vet (builtin static analysis)
lint:
	go vet ./...

## watch: run the file watcher on the example config
watch: build
	./bin/$(BINARY) watch $(EXAMPLE)

## validate: validate the example config
validate: build
	./bin/$(BINARY) validate $(EXAMPLE)

## export-dotenv: export example config as .env format
export-dotenv: build
	./bin/$(BINARY) export $(EXAMPLE) --format dotenv

## export-json: export example config as JSON
export-json: build
	./bin/$(BINARY) export $(EXAMPLE) --format json

## clean: remove build artifacts
clean:
	rm -rf bin/

## help: list all targets
help:
	@grep -E '^##' Makefile | sed 's/## //'
