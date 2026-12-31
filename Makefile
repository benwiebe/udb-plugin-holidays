.PHONY: build test race vet check clean deps tidy

build:
	go build ./...

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

check: build test vet

clean:

deps:
	go mod download
	go mod verify

tidy:
	go mod tidy
