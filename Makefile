.PHONY: up down reset api web ci

up:
	docker compose up --build

down:
	docker compose down

reset:
	docker compose down -v && docker compose up --build

api:
	cd api && gofmt -l . && go vet ./... && go test -race ./... && go build -o /dev/null ./cmd/server

web:
	cd web && npm run lint && npm run typecheck && npm test && npm run build

ci: api web
