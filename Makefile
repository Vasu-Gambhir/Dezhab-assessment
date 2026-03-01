.PHONY: build run test docker-up docker-down migrate-up migrate-down tidy

build:
	go build -o tmp/server ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./... -v -count=1

tidy:
	go mod tidy

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api

migrate-up:
	migrate -path migrations -database "postgres://bloguser:blogpass@localhost:5432/goblog?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://bloguser:blogpass@localhost:5432/goblog?sslmode=disable" down

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name
