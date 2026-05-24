# 任務：TASK-015-定義請求 DTO

**狀態**：已完成
**需求**：REQ-007
**執行者**：Backend-Agent
**依賴**：TASK-014

**說明**：為所有現有 API 端點定義請求 DTO，封裝進入的請求參數，並為驗證層做準備。

## 步驟：
- [x] 建立 `projects/agent-fullstack/agent-fullstack-backend/code/dto/auth_request.go`（例如：LoginRequest、RefreshRequest）。
- [x] 建立 `projects/agent-fullstack/agent-fullstack-backend/code/dto/user_request.go`（例如：CreateUserRequest、UpdateUserRequest）。
- [x] 為每個請求 DTO 的欄位定義驗證標籤（例如：使用 `validator` 套件的 `required`、`email` 等標籤）。

## 結果：
成功在 `dto` 套件中定義認證與使用者管理的請求 DTO。已新增 binding 標籤（required、email），確保 Gin 框架可正確執行驗證。
