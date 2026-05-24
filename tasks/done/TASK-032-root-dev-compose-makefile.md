# 任務：TASK-032 Root Dev Compose + Makefile 整合

**狀態**：已完成
**需求**：REQ-012
**執行者**：Infra-Agent
**依賴**：TASK-029, TASK-030

**說明**：在專案根目錄建立 `docker-compose.dev.yml`，整合前後端 dev 容器與 Nginx，並在 `Makefile` 新增 `dev-up` / `dev-down` 指令。

## 步驟：
- [x] 建立 `docker-compose.dev.yml`（與既有 `docker-compose.yaml` 同層級）：
  - 後端服務：使用 `Dockerfile.dev`，volume mount `agent-fullstack-backend/code:/app`，volume mount SQLite storage，保留環境變數
  - 前端服務：使用 `Dockerfile.dev`，volume mount `agent-fullstack-frontend/code:/app`，port 5173 暴露
  - Nginx 服務：沿用既有設定（代理 `/api` → 後端，`/` → 前端 dev server port）
  - 確認 `node_modules` 使用匿名 volume 避免被 host 覆蓋（`/app/node_modules`）
- [x] 更新 `Makefile`：新增 `dev-up`（`docker compose -f docker-compose.dev.yml up -d`）與 `dev-down`（`docker compose -f docker-compose.dev.yml down`）
- [x] 驗證 `make dev-up` 可正常啟動，後端 `/api/v1/health` 回應正常

## Result：
已完成（2026-05-24）。建立了三個產出物：
1. `agent-fullstack-nginx/docker/nginx.conf.dev`：frontend upstream 指向 5173 埠，location / 加入 WebSocket headers 支援 Vite HMR。
2. `docker-compose.dev.yml`：整合前後端 dev 容器與 nginx:alpine，frontend 使用匿名 volume 保護 node_modules，backend volume mount 整個目錄含 .air.toml，nginx 直接 volume mount nginx.conf.dev。
3. `Makefile`：新增 `COMPOSE_DEV` 變數、`dev-up` / `dev-down` targets，並更新 `.PHONY` 宣告。
