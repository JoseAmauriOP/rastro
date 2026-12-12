.PHONY: run migrate migrate-test test-db sqlc test

run:
	set -a && . ./.env && set +a && go run ./cmd/server

migrate:
	set -a && . ./.env && set +a && goose -dir migrations postgres "host=$$POSTGRES_HOST port=$$POSTGRES_PORT user=$$POSTGRES_USER password=$$POSTGRES_PASSWORD dbname=$$POSTGRES_DB" up

migrate-test:
	set -a && . ./.env && set +a && goose -dir migrations postgres "host=$$POSTGRES_HOST port=$$POSTGRES_PORT user=$$POSTGRES_USER password=$$POSTGRES_PASSWORD dbname=rastro_test" up

test-db:
	set -a && . ./.env && set +a && docker compose exec postgres createdb -U "$$POSTGRES_USER" rastro_test

sqlc:
	docker run --rm --user "$$(id -u):$$(id -g)" -v "$$(pwd)":/src -w /src sqlc/sqlc:1.31.1 generate

test:
	set -a && . ./.env && set +a && POSTGRES_DB=rastro_test go test ./...
