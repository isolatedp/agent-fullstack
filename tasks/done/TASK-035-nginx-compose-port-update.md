# 任務：TASK-035 Nginx 與 Compose Port 全面更新

**狀態**：已完成
**需求**：REQ-013
**執行者**：Infra-Agent
**依賴**：無

**說明**：將 nginx 設定與 docker-compose 中所有 port 參照由舊值更新至新值（backend 8080→9000，frontend dev 5173→3000）。

## 步驟：
- [x] 更新 `agent-fullstack-nginx/docker/nginx.conf`：backend upstream `server agent-fullstack-backend:8080` → `:9000`
- [x] 更新 `agent-fullstack-nginx/docker/nginx.conf.dev`：backend upstream `:8080` → `:9000`，frontend upstream `:5173` → `:3000`
- [x] 更新 `docker-compose.yaml`：backend ports `8080:8080` → `9000:9000`
- [x] 更新 `docker-compose.dev.yml`：backend ports `8080:8080` → `9000:9000`

## Result：
2026-05-24 由 Infra-Agent 執行完成。已更新 nginx.conf（backend 8080→9000）、nginx.conf.dev（backend 8080→9000，frontend 5173→3000）、docker-compose.yaml（backend ports 8080→9000）、docker-compose.dev.yml（backend ports 8080→9000），共 4 個檔案，全部變更符合預期。
