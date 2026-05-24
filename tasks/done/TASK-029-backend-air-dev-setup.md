# 任務：TASK-029 後端 Air Live Reload 開發環境

**狀態**：待執行
**需求**：REQ-012
**執行者**：Backend-Agent
**依賴**：無

**說明**：為後端建立開發模式容器設定。使用 Air 監控 `.go` 檔變更並自動重新編譯，source code 以 volume 掛入，不需重建 image。

## 步驟：
- [x] 在 `agent-fullstack-backend/` 根目錄建立 `.air.toml`（設定 build 指令、監聽目錄、排除 `tmp/`）
- [x] 在 `agent-fullstack-backend/docker/` 建立 `Dockerfile.dev`（基於 `golang:1.23-alpine`，安裝 gcc musl-dev、Air，設定 CGO_ENABLED=1，WORKDIR `/app`，CMD `air`）
- [x] 確認 `.air.toml` build 指令能正確編譯（`cd code && go build -o ../tmp/main .`）

## Result：
已完成（2026-05-24）。建立 `.air.toml` 於 `agent-fullstack-backend/` 根目錄，設定 Air 監聽 `code/` 目錄、build 指令為 `cd code && go build -o ../tmp/main .`、binary 輸出至 `./tmp/main`。建立 `docker/Dockerfile.dev` 基於 `golang:1.23-alpine`，安裝 `gcc musl-dev` 支援 CGO，安裝 Air latest，設定 `CGO_ENABLED=1`，WORKDIR `/app`，CMD `air`。開發時只需 volume mount `agent-fullstack-backend/` 至 `/app`，Air 即可監控 `.go` 變更並自動重新編譯，無需重建 Docker image。
