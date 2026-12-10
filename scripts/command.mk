.PHONY: generate-api
generate-api:
	@bash ./scripts/generate.sh

.PHONY: up
up:
	docker compose up -d

.PHONY: up-ser
up-ser:
	docker compose up -d points-service route-service

.PHONY: down
down:
	docker compose down

.PHONY: cov
cov:
	go test -cover ./... 

.PHONY: mock
mock:
	mockery

.PHONY: build
build:
	docker compose build points-service route-service
