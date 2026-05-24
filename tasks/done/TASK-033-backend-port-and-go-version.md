# 任務：TASK-033 後端 Port 變更與 Go 版本對齊

**狀態**：已完成
**需求**：REQ-013
**執行者**：Backend-Agent
**依賴**：無

**說明**：將後端 port 從 hardcode 8080 改為讀取環境變數（預設 9000），更新 .env，並將生產 Dockerfile base image 升至 golang:1.25-alpine。

## 步驟：
- [x] 讀取 `code/main.go`，將 `r.Run(":8080")` 改為讀取 `os.Getenv("PORT")`，port 為空時 fallback 至 `"9000"`
- [x] 更新 `code/.env`：`PORT=8080` → `PORT=9000`
- [x] 更新 `docker/Dockerfile`：`FROM golang:1.23-alpine AS build` → `FROM golang:1.25-alpine AS build`

## Result：
2026-05-24 完成。`main.go` 新增 `os` import，port 改由 `os.Getenv("PORT")` 讀取，fallback 為 `"9000"`；`code/.env` PORT 值更新為 9000；`docker/Dockerfile` base image 升至 `golang:1.25-alpine`。
