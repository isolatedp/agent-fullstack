# 需求：REQ-013 對齊版本與統一 Port

**來源**：CLI 對話
**日期**：2026-05-24

## 需求說明
1. **版本對齊**：開發環境後端使用 `golang:1.25-alpine`，生產環境使用 `golang:1.23-alpine`，兩者不一致。統一升至 `golang:1.25-alpine`。
2. **前端 Port 統一**：開發環境 Vite dev server 使用 5173，生產環境使用 3000。統一改為 3000。
3. **後端 Port 變更**：開發與生產均由 8080 改為 9000。main.go 目前 hardcode `:8080`，需改為讀取環境變數。
4. 由於開發與生產不會同時啟動，Port 不需區分。

## 改動清單
- `main.go`：port 改從 env 讀取，預設 9000
- `.env`：PORT=8080 → PORT=9000
- `Dockerfile`（prod backend）：golang:1.23 → 1.25
- `docker-compose.yaml`：backend port 8080→9000
- `docker-compose.dev.yml`：backend port 8080→9000
- `vite.config.ts`：server.port 5173→3000
- `Dockerfile.dev`（frontend）：EXPOSE 5173→3000
- `nginx.conf`（prod）：backend upstream 8080→9000
- `nginx.conf.dev`：backend upstream 8080→9000，frontend upstream 5173→3000
