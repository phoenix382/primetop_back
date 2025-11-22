.PHONY: generate_sertificate deploy up down logs migrate swag

help: 
	@echo generate_sertificate: Генерация временного самописного TLS-сертификата

generate_sertificate:
	openssl req -x509 -nodes -days 365 -newkey rsa:4096 -keyout reverse-proxy/certs/privkey.pem -out reverse-proxy/certs/fullchain.pem -subj "/CN=primetop.local"

deploy: network ## Build and start stack in detached mode
	docker compose up -d --build

up: deploy ## Alias of deploy

down: ## Stop containers
	docker compose down

logs: ## Tail logs
	docker compose logs -f

migrate: ## Run migrator once (if needed)
	docker compose run --rm migrator || true

swag: ## Regenerate swagger docs (requires swag installed)
	swag init -g cmd/main.go -o docs