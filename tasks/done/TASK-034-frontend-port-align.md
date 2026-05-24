# 任務：TASK-034 前端 Port 統一為 3000

**狀態**：待執行
**需求**：REQ-013
**執行者**：Frontend-Agent
**依賴**：無

**說明**：開發環境 Vite dev server 目前使用 port 5173，生產使用 3000。將開發環境統一改為 3000。

## 步驟：
- [x] 更新 `code/vite.config.ts`：`server.port: 5173` → `server.port: 3000`
- [x] 更新 `docker/Dockerfile.dev`：`EXPOSE 5173` → `EXPOSE 3000`

## Result：
2026-05-24 Frontend-Agent 完成。已將 Vite dev server port 及 Dockerfile EXPOSE 從 5173 統一改為 3000，與生產環境一致。
