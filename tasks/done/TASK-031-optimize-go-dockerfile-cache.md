# 任務：TASK-031 優化 Go Dockerfile Layer Cache

**狀態**：待執行
**需求**：REQ-012
**執行者**：Backend-Agent
**依賴**：無

**說明**：調整現有 `agent-fullstack-backend/docker/Dockerfile` 的 COPY 順序，確保 `go.mod` / `go.sum` 在 source code 之前被複製，使 `go mod download` 步驟在模組未變更時命中 Docker layer cache。

## 步驟：
- [x] 讀取現有 `Dockerfile` 確認目前 COPY 順序
- [x] 若 `go.mod` / `go.sum` 未優先 COPY，修改為：先 `COPY go.mod go.sum ./` + `RUN go mod download`，再 `COPY . .`
- [x] 確認修改後 layer 順序正確（go.mod → download → source → build）

## Result：
已於 2026-05-24 完成優化。原 Dockerfile Stage 1 以單一 `COPY agent-fullstack-backend/code/ .` 複製所有 source，導致任何 `.go` 檔變更都使 `go mod download` cache 失效。已拆分為兩步：先 `COPY go.mod go.sum ./` + `RUN go mod download`，再 `COPY agent-fullstack-backend/code/ .`，使模組未變更時 `go mod download` layer 可命中 Docker cache，縮短生產建置時間。Stage 2 保持不變。
