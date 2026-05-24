# 任務：TASK-017-重構 Controller 使用 DTO

**狀態**：已完成
**需求**：REQ-007
**執行者**：Backend-Agent
**依賴**：TASK-016

**說明**：重構 Controller，移除手動參數提取邏輯，改用預先驗證的請求 DTO。

## 步驟：
- [x] 更新 `auth_controller.go`，使用 `dto.LoginRequest` 等 DTO。
- [x] 更新 `user_controller.go`，使用 `dto.CreateUserRequest` 等 DTO。
- [x] 移除 Controller 函數中所有手動 `ctx.BindJSON` 或手動欄位檢查。
- [x] 確保 Controller 僅在輸入驗證通過後，以驗證好的 DTO 呼叫 Logic 層。

## 結果：
成功重構 `AuthController` 與 `UserController`。本地請求結構已移除，統一改用集中式 `dto` 套件。手動綁定邏輯已替換為 `validator.ValidateRequest`，確保 Controller 在輸入驗證通過後才執行業務邏輯。
