.PHONY : run build test lint migrate-up migrate-down docker-up docker-down

run:
	go run ./cmd/api

build:
	go build -o server ./cmd/api

test:
	go test -v -race ./...

lint:
	golangci-lint run

migrate-up:
	migrate -path db/migrations -database "${DATABASE_URL}" up

migrate-down:
	migrate -path db/migrations -database "${DATABASE_URL}" down

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down -v