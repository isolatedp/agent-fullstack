# 任務：TASK-012-重構種子資料邏輯

**狀態**：已完成
**需求**：REQ-006
**執行者**：Backend-Agent
**依賴**：TASK-011

**說明**：透過搬移資料庫種子邏輯，消除 `core` 對 `repositories` 的依賴。

## 步驟：
- [x] 將 `SeedDatabase` 函數從 `core/app.go` 移至新套件 `core/seed/seed.go` 或直接移入 `main.go`。
- [x] 更新 `main.go`，從新位置呼叫種子函數。
- [x] 從 `core/app.go` 中移除 `repositories` 與 `services` 的引用（若不再需要）。
- [x] 確認 `core` 不再依賴 `repositories`。

## 結果：
確認種子邏輯已移至 `core/seed/seed.go`，並在 `main.go` 中正確呼叫。`core/app.go` 不再包含種子邏輯或對 repositories 的依賴，循環依賴已有效消除。
