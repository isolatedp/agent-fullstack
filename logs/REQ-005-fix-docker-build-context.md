# 需求：REQ-005-修復 Docker Build Context

**狀態**：已完成
**說明**：修復 `docker compose build` 時發生的 `context` 路徑錯誤，確保所有組件（Frontend、Backend、Nginx）能正確讀取建置檔案。

## 問題分析：
- **根本原因**：`docker-compose.yaml` 原本將 `build.context` 設定在各組件的 `docker/` 子目錄中。
- **影響**：
  1. 後端與前端嘗試 `COPY code/ .` 時，因 `code/` 在上下文之外而導致 `not found`。
  2. Nginx 嘗試 `COPY nginx.conf ...` 時，同樣因 context 限制無法在根目錄外找到設定檔。

## 解決方案：
- **提升 Context 層級**：將所有服務的 `build.context` 統一提升至專案根目錄（`.`）。
- **路徑對齊**：
  - 更新後端／前端 `Dockerfile`，將 `COPY code/` 改為 `COPY agent-fullstack-xxx/code/`。
  - 更新 Nginx `Dockerfile`，將 `COPY nginx.conf` 改為 `COPY agent-fullstack-nginx/docker/nginx.conf`。
