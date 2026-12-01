.PHONY: up
up: 
	docker compose up -d

.PHONY: down
down: 
	docker compose down

.PHONY: run-game
run-game: 
	go run ./cmd/game

.PHONY: run-stats
run-stats:
	go run ./cmd/stats

.PHONY: cov
cov: 
	go test -cover ./...

.PHONY: mock
mock:
	mockery

.PHONY: generate-api
generate-api:
	@./scripts/generate.sh