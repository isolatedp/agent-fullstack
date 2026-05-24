# 任務：TASK-009-實作 Makefile

**狀態**：已完成
**需求**：REQ-004
**執行者**：Infrastructure-Agent
**依賴**：無

**說明**：為 `agent-fullstack` 專案實作根目錄 Makefile，簡化系統與組件層級的啟動流程。

## 步驟：
- [x] 建立 `projects/agent-fullstack/Makefile`，包含以下目標：
    - `up`：`docker-compose up -d`（根目錄）
    - `down`：`docker-compose down`（根目錄）
    - `backend-up`：`docker-compose -f agent-fullstack-backend/docker/docker-compose.local.yml up -d`
    - `backend-down`：`docker-compose -f agent-fullstack-backend/docker/docker-compose.local.yml down`
    - `frontend-up`：`docker-compose -f agent-fullstack-frontend/docker/docker-compose.local.yml up -d`
    - `frontend-down`：`docker-compose -f agent-fullstack-frontend/docker/docker-compose.local.yml down`
- [x] 新增 `.PHONY` 目標，防止與同名檔案衝突。
- [x] 為每個目標新增 echo 提示訊息，告知使用者正在啟動哪個環境。

## 結果：
Makefile 已成功建立於專案根目錄，所有目標均可正常執行。
