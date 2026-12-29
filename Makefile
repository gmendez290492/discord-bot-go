GO_IMAGE ?= golang:1.25
DOCKER_GO = docker run --rm -v "$(CURDIR):/src" -w /src $(GO_IMAGE)

.PHONY: test test-unit test-e2e vet fmt build docker-test docker-build

test:
	go test -race -v -cover ./...

test-unit:
	go test -race -v -cover ./internal/...

test-e2e:
	go test -race -v ./tests/e2e/...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

build:
	go build -o bin/discord-bot ./cmd/bot

docker-test:
	$(DOCKER_GO) go test -race -v -cover ./...

docker-build:
	$(DOCKER_GO) go build -o bin/discord-bot ./cmd/bot
