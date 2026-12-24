.PHONY: db-up db-down db-vector api worker check test-integration

db-up:
	docker compose up -d --wait postgres

db-down:
	docker compose down

db-vector:
	docker compose exec -T postgres psql -U link_helper -d link_helper -v ON_ERROR_STOP=1 -c 'CREATE EXTENSION IF NOT EXISTS vector;'

api:
	cd backend/api && go run ./cmd/api

worker:
	cd backend/worker && go run ./cmd/worker

check:
	go test ./backend/api/... ./backend/worker/...
	pnpm typecheck

# TEST_DATABASE_URL must point to a disposable database where schemas can be created.
test-integration:
	@test -n "$$TEST_DATABASE_URL" || (echo "Set TEST_DATABASE_URL to a dedicated test database" >&2; exit 1)
	go test -count=1 -v ./backend/api/... -run Integration
