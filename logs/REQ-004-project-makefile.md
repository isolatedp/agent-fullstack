# 需求：REQ-004-專案 Makefile

**狀態**：已完成
**說明**：為 `agent-fullstack` 專案建立一個 `Makefile`，旨在簡化專案的啟動與管理流程，特別是區分「全系統啟動」與「單一組件（如後端）啟動」的操作。

## 技術需求：
- **全系統啟動**：提供指令快速啟動根目錄的 `docker-compose.yaml`（包含 Frontend、Backend、Nginx）。
- **後端獨立啟動**：提供指令僅啟動 `agent-fullstack-backend` 的本地環境（`docker/docker-compose.local.yml`），用於開發與調試。
- **前端獨立啟動**：提供指令僅啟動 `agent-fullstack-frontend` 的本地環境（`docker/docker-compose.local.yml`）。
- **清理指令**：提供停止並移除容器的指令。
- **易用性**：Makefile 需放置於專案根目錄，指令需直觀（例如 `make up`、`make backend-up`）。

## 驗證標準：
- 執行 `make up` 能成功啟動全端服務。
- 執行 `make backend-up` 能僅啟動後端服務且能正常訪問 `/health`。
- 執行 `make down` 能正確清理環境。
