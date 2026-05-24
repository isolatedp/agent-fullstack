# 任務：TASK-016-實作驗證層

**狀態**：已完成
**需求**：REQ-007
**執行者**：Backend-Agent
**依賴**：TASK-015

**說明**：實作請求驗證層，在請求抵達 Controller 之前進行攔截。

## 步驟：
- [x] 建立 `core/validator` 套件或工具，處理 DTO 綁定與驗證。
- [x] 實作機制（例如 Gin middleware 或輔助函數），將 JSON 請求綁定至對應的請求 DTO 並執行驗證。
- [x] 確保驗證失敗時，在進入 Controller 之前回傳一致的 `dto.ApiResponse` 錯誤訊息。

## 結果：
成功在 `core/validator/validator.go` 實作泛型 `validator` 套件，使用 Go 泛型。`ValidateRequest` 函數負責處理 JSON 綁定與驗證，失敗時回傳一致的 `dto.ApiResponse`，有效將驗證邏輯與 Controller 解耦。
