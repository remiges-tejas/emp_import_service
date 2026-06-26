.PHONY: sqlc-generate migrate-up migrate-down migrate-status db-reset build run tidy install-go-migrate infra-up infra-down infra-ps

MYSQL_DSN ?= $(shell [ -f .env ] && grep ^MYSQL_DSN .env | cut -d= -f2- || echo "appuser:apppass@tcp(localhost:3306)/employee_db?parseTime=true&charset=utf8mb4")

# ─── Infra (Podman) ──────────────────────────────────────────────────────────

infra-up:
	podman-compose up -d

infra-down:
	podman-compose down

infra-ps:
	podman-compose ps

# ─── sqlc ────────────────────────────────────────────────────────────────────

sqlc-generate:
	@echo "========================================="
	@echo "Generating sqlc code..."
	@echo "========================================="
	cd db && sqlc generate
	@echo "✓ sqlc generation complete (db/sqlc-gen/)"

# ─── Migrations ──────────────────────────────────────────────────────────────

migrate-up:
	@echo "========================================="
	@echo "Running schema migrations (up)..."
	@echo "========================================="
	migrate -path db/migrations -database "mysql://$(MYSQL_DSN)" up
	@echo "✓ Migrations applied successfully"

migrate-down:
	@echo "========================================="
	@echo "Rolling back all migrations (down)..."
	@echo "========================================="
	migrate -path db/migrations -database "mysql://$(MYSQL_DSN)" down
	@echo "✓ Migrations rolled back — run 'make migrate-up' to re-apply"

migrate-status:
	@echo "========================================="
	@echo "Migration status..."
	@echo "========================================="
	migrate -path db/migrations -database "mysql://$(MYSQL_DSN)" version
	@echo "========================================="

db-reset:
	@echo "========================================="
	@echo "Resetting database (down then up)..."
	@echo "========================================="
	migrate -path db/migrations -database "mysql://$(MYSQL_DSN)" down
	migrate -path db/migrations -database "mysql://$(MYSQL_DSN)" up
	@echo "✓ Database reset complete"

install-go-migrate:
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.1

# ─── Build / Run ─────────────────────────────────────────────────────────────

build:
	@echo "========================================="
	@echo "Building..."
	@echo "========================================="
	go build -o bin/server ./cmd/server/
	@echo "✓ Binary at bin/server"

run:
	@bash -c 'if [ -f .env ]; then set -a && source .env && set +a; fi; \
		go run ./cmd/server/'

tidy:
	go mod tidy

# ─── All ─────────────────────────────────────────────────────────────────────

all: tidy sqlc-generate migrate-up build
	@echo "========================================="
	@echo "Setup complete — run '\''make run'\'' to start."
	@echo "========================================="
