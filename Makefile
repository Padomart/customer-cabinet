.PHONY: dev test build docker run

dev:
	cd web && npm ci
	go build -o bin/server ./cmd/server
	@PORT=8080 ./bin/server & api=$$!; \
	trap 'kill "$$api" 2>/dev/null || true' EXIT; \
	cd web && npm run dev

test:
	go vet ./...
	go test -race ./...
	cd web && npm ci && npm test

build:
	cd web && npm ci && npm run build
	CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/server ./cmd/server

docker:
	docker compose build

run: build
	./bin/server
