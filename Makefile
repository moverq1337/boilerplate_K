.PHONY: help up down logs infra-up infra-down dev-backend dev-frontend seed test test-backend test-frontend lint build ansible-bootstrap ansible-deploy

help:
	@echo "CRM Boilerplate commands:"
	@echo "  make up            - Build and start full stack via Docker Compose (Traefik on http://localhost)"
	@echo "  make down          - Stop full stack"
	@echo "  make logs          - Follow Docker Compose logs"
	@echo "  make infra-up      - Start Postgres, Redis, Kafka, MinIO, Mailpit for local development"
	@echo "  make infra-down    - Stop local dev infrastructure"
	@echo "  make dev-backend   - Run Go API locally"
	@echo "  make dev-frontend  - Run Vite dev server locally"
	@echo "  make seed          - Run database seeder locally"
	@echo "  make test          - Run backend and frontend tests"
	@echo "  make lint          - Run backend vet and frontend lint/typecheck"
	@echo "  make build         - Build backend binary and frontend bundle"
	@echo "  make ansible-bootstrap - Provision servers via Ansible (INV=production)"
	@echo "  make ansible-deploy    - Deploy CRM stack via Ansible (INV=production)"

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

infra-up:
	docker compose -f docker-compose.dev.yml up -d

infra-down:
	docker compose -f docker-compose.dev.yml down

dev-backend:
	cd backend && go run ./cmd/api

dev-frontend:
	cd frontend && npm run dev

seed:
	cd backend && go run ./cmd/seed

test: test-backend test-frontend

test-backend:
	cd backend && go test -race -cover ./...

test-frontend:
	cd frontend && npm run test

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint && npm run typecheck

build:
	cd backend && go build -o bin/api ./cmd/api && go build -o bin/seed ./cmd/seed
	cd frontend && npm run build

INV ?= staging

ansible-bootstrap:
	cd infrastructure/ansible && ansible-playbook -i inventories/$(INV)/hosts.ini playbooks/bootstrap.yml --ask-vault-pass

ansible-deploy:
	cd infrastructure/ansible && ansible-playbook -i inventories/$(INV)/hosts.ini playbooks/deploy.yml --ask-vault-pass
