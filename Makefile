.PHONY: dev migrate sqlc build

dev:
	docker compose up --build

migrate:
	docker compose run --rm --entrypoint /usr/local/bin/migrate api

sqlc:
	sqlc generate

build:
	cd web && npm run build
	go build ./cmd/roadtrip ./cmd/migrate
