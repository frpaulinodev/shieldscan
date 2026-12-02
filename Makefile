# ShieldScan · by FR · FRPROGRAMITY
.PHONY: dev test lint build

dev:
	cd backend && go run ./cmd/api

test:
	cd backend && go test -race ./...
	cd app && flutter test

lint:
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd app && flutter analyze

build:
	cd backend && go build -o bin/api ./cmd/api
	cd app && flutter build web
