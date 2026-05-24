# 需求：REQ-012 改善開發工作流程

**來源**：CLI 對話
**日期**：2026-05-24

## 需求說明
目前前後端每次開發異動都需要重建 Docker image，耗時過長。需改善兩個面向：

1. **開發熱更新環境**：建立獨立的 `docker-compose.dev.yml`，以 volume mount 掛載 source code，前端使用 Vite dev server（HMR），後端使用 Air live reload，存檔即反映變更，不需重建 image。
2. **Go Dockerfile Layer Cache 優化**：確保 `go.mod` / `go.sum` 先於 source code COPY，使依賴下載步驟在模組未變更時可命中 cache，縮短生產建置時間。

## 驗收條件
- `make dev-up` 啟動所有服務（前端 HMR + 後端 Air）
- `make dev-down` 關閉
- 修改 `.go` 檔後 < 5s 後端自動重啟
- 修改 `.vue` / `.ts` 檔後瀏覽器即時反映（Vite HMR）
- `go.mod` 未變更時，`docker compose build` 不重新執行 `go mod download`
