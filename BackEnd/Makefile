.PHONY: build run test seed docker-up docker-down

build:
	go build -o bin/api ./cmd/api

run: build
	./bin/api

test:
	go test ./... -count=1

seed:
	go run ./scripts/seed

docker-up:
	docker compose -f deployments/docker/docker-compose.yml up -d --build

docker-down:
	docker compose -f deployments/docker/docker-compose.yml down