# ==============================================================================
# Agent Fullstack Project Management Makefile
# ==============================================================================

# 變數定義：指定不同的 Docker Compose 檔案路徑
COMPOSE_GLOBAL   = docker-compose
COMPOSE_BACKEND  = docker-compose -f agent-fullstack-backend/docker/docker-compose.local.yml
COMPOSE_FRONTEND = docker-compose -f agent-fullstack-frontend/docker/docker-compose.local.yml
COMPOSE_DEV      = docker-compose -f docker-compose.dev.yml

# 防止 Makefile 與同名檔案衝突
.PHONY: up down dev-up dev-down backend-up backend-down frontend-up frontend-down build logs restart clean

# ------------------------------------------------------------------------------
# 全系統控制 (Global)
# ------------------------------------------------------------------------------

up:
	@echo "🛠️ Building and starting full system (Frontend, Backend, Nginx)..."
	$(COMPOSE_GLOBAL) build
	$(COMPOSE_GLOBAL) up -d
	@echo "✅ Full system is up and updated! Access via Nginx global proxy."

down:
	@echo "🛑 Stopping full system..."
	$(COMPOSE_GLOBAL) down
	@echo "✅ Full system stopped."

dev-up:
	@echo "🔥 Starting dev environment (HMR + Air live reload)..."
	$(COMPOSE_DEV) up --build -d
	@echo "✅ Dev environment is up! Frontend: http://localhost, Backend: http://localhost/api"

dev-down:
	@echo "🛑 Stopping dev environment..."
	$(COMPOSE_DEV) down
	@echo "✅ Dev environment stopped."

# ------------------------------------------------------------------------------
# 後端獨立控制 (Backend Only)
# ------------------------------------------------------------------------------

backend-up:
	@echo "🛠️ Building and starting Backend independently..."
	$(COMPOSE_BACKEND) build
	$(COMPOSE_BACKEND) up -d
	@echo "✅ Backend is up and updated! Please verify at http://localhost:8080/health"

backend-down:
	@echo "🛑 Stopping Backend..."
	$(COMPOSE_BACKEND) down
	@echo "✅ Backend stopped."

# ------------------------------------------------------------------------------
# 前端獨立控制 (Frontend Only)
# ------------------------------------------------------------------------------

frontend-up:
	@echo "🛠️ Building and starting Frontend independently..."
	$(COMPOSE_FRONTEND) build
	$(COMPOSE_FRONTEND) up -d
	@echo "✅ Frontend is up and updated!"

frontend-down:
	@echo "🛑 Stopping Frontend..."
	$(COMPOSE_FRONTEND) down
	@echo "✅ Frontend stopped."

# ------------------------------------------------------------------------------
# 維護與除錯 (Maintenance)
# ------------------------------------------------------------------------------

build:
	@echo "🛠️ Rebuilding all images..."
	$(COMPOSE_GLOBAL) build
	@echo "✅ Build complete."

logs:
	@echo "📜 Following system logs (Ctrl+C to stop)..."
	$(COMPOSE_GLOBAL) logs -f

restart: down up

clean:
	@echo "🧹 Cleaning up orphaned containers and volumes..."
	$(COMPOSE_GLOBAL) down --remove-orphans
	@echo "✅ Cleanup complete."
