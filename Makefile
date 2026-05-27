.PHONY: dev build run test lint migrate-up migrate-down

# ─── Development ──────────────────────────────────────────────────────

dev:
	@echo "Starting dev server with hot reload..."
	air

run:
	go run ./cmd/server

build:
	CGO_ENABLED=0 go build -o ./tmp/server ./cmd/server

# ─── Database ─────────────────────────────────────────────────────────

migrate-up:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir internal/database/migrations -seq $$name

# ─── Quality ──────────────────────────────────────────────────────────

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

vet:
	go vet ./...

# ─── Docker ───────────────────────────────────────────────────────────

docker-build:
	docker build -t vdohide-go .

docker-run:
	docker-compose up -d

docker-down:
	docker-compose down

# ─── Dependencies ─────────────────────────────────────────────────────

deps:
	go mod tidy
	go mod download
