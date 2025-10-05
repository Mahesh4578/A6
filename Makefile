PHONY: all build run test clean deploy

# Variables
APP_NAME := my-ecommerce-app
BACKEND_DIR := backend
FRONTEND_DIR := frontend
HELM_CHART_DIR := helm

all: build

# Backend
build-backend:
	@echo "Building backend..."
	@cd $(BACKEND_DIR) && go build -o ../$(APP_NAME) cmd/server/main.go

run-backend:
	@echo "Running backend..."
	@./$(APP_NAME)

# Frontend
build-frontend:
	@echo "Building frontend..."
	@cd $(FRONTEND_DIR) && npm install && npm run build

run-frontend:
	@echo "Running frontend..."
	@cd $(FRONTEND_DIR) && npm start

# Docker
build-docker:
	@echo "Building docker image..."
	@docker build -t $(APP_NAME):latest .

run-docker:
	@echo "Running docker container..."
	@docker run -p 8080:8080 $(APP_NAME):latest

# Helm
deploy-helm:
	@echo "Deploying with Helm..."
	@helm install $(APP_NAME) $(HELM_CHART_DIR)/$(APP_NAME)

# General
build: build-backend build-frontend

run: run-backend run-frontend

test:
	@echo "Running tests..."
	@cd $(BACKEND_DIR) && go test -v ./...

clean:
	@echo "Cleaning up..."
	@rm -f $(APP_NAME)
	@cd $(FRONTEND_DIR) && rm -rf node_modules build