# 任務：TASK-024-修復後端啟動序列

**狀態**：已完成
**需求**：REQ-009
**執行者**：Backend-Agent
**依賴**：無

**說明**：修復後端的 runtime panic，確保資料庫設定在種子初始化流程啟動之前已完成初始化。

## 步驟：
- [x] 修改 `projects/agent-fullstack/agent-fullstack-backend/code/main.go`，確保 `config.InitConfig()` 在 `seed.SeedDatabase()` 之前被呼叫。
- [x] 使用 `docker-compose build agent-fullstack-backend` 重新建置後端映像檔。
- [x] 僅啟動後端服務，確認容器不會退出。
- [x] 確認日誌中出現「Database connection established」與「Database seeding completed successfully」。

## 結果：
完成於 2026-05-24。執行期間發現第二個阻擋問題：Dockerfile 以 `CGO_ENABLED=0` 編譯，但 `mattn/go-sqlite3` 需要 CGO。修復方式：在 build stage 加入 `gcc musl-dev`，並改為 `CGO_ENABLED=1`。後端容器現在成功啟動且保持 `Up` 狀態。日誌確認：「Database connection established」、「Database seeding completed successfully」，伺服器監聽 `:8080`。
