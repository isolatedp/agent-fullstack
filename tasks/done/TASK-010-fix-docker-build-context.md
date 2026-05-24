# 任務：TASK-010-修復 Docker Build Context

**狀態**：已完成
**需求**：REQ-005
**執行者**：Infrastructure-Agent
**依賴**：無

**說明**：調整 Docker 建置 context 與 COPY 路徑，解決建置時發生的「找不到檔案」錯誤。

## 步驟：
- [x] 將 `docker-compose.yaml` 的 build context 更新為根目錄（`.`）。
- [x] 更新 `agent-fullstack-backend/docker/Dockerfile` 中的 COPY 路徑。
- [x] 更新 `agent-fullstack-frontend/docker/Dockerfile` 中的 COPY 路徑。
- [x] 更新 `agent-fullstack-nginx/docker/Dockerfile` 中的 COPY 路徑，以對齊根目錄 context。

## 結果：
Build context 不一致問題已修復。Docker 現在能從專案根目錄正確存取 `code/` 目錄。
完成時間：2026-05-23
