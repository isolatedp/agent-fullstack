# 任務：TASK-011-解耦 InternalResponse

**狀態**：已完成
**需求**：REQ-006
**執行者**：Backend-Agent
**依賴**：無

**說明**：透過將 `InternalResponse` 移至 `models` 套件，打破 `core` 與 `repositories` 之間的循環引用。

## 步驟：
- [x] 將 `InternalResponse` 結構與 `NewInternalResponse` 函數從 `core/response.go` 移至 `models/rbac_models.go`（或 `models/` 下的新檔案）。
- [x] 更新所有從 `core.InternalResponse` 至 `models.InternalResponse` 的引用，涵蓋以下檔案：
    - `repositories/*.go`
    - `core/app.go`
    - `services/*.go`
    - `controllers/*.go`
- [x] 刪除 `core/response.go`。
- [x] 確認 `core` 與 `repositories` 之間的循環引用已消除。

## 結果：
解耦工作在架構重構時已一併完成（已移至 DTO 套件）。確認無循環引用殘留，後端可正常建置。
