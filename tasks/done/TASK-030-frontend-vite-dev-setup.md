# 任務：TASK-030 前端 Vite HMR 開發環境

**狀態**：待執行
**需求**：REQ-012
**執行者**：Frontend-Agent
**依賴**：無

**說明**：為前端建立開發模式容器設定。容器內執行 `vite dev`，source code 以 volume 掛入，瀏覽器透過 HMR 即時反映變更。

## 步驟：
- [x] 在 `agent-fullstack-frontend/docker/` 建立 `Dockerfile.dev`（基於 `node:20-alpine`，WORKDIR `/app`，CMD `npm run dev`，不執行 build）
- [x] 確認 `vite.config.ts` 的 `server.host` 設為 `0.0.0.0`（讓容器對外暴露 dev server）
- [x] 確認 `vite.config.ts` 的 `server.port` 明確設定（預設 5173）

## Result：
完成 Vite HMR 開發環境設定。已在 `vite.config.ts` 新增 `server` 區段（`host: '0.0.0.0'`、`port: 5173`），並建立 `docker/Dockerfile.dev`（`node:20-alpine`，WORKDIR `/app`，啟動時執行 `npm install && npm run dev`，source code 由 volume 掛入）。開發時無需重建 Docker image，修改 `.vue`/`.ts` 可即時 HMR。完成日期：2026-05-24。
