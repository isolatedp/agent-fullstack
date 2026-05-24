# TASK-050: Logout 改用 ValidateRequest

- **Assignee**: Backend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / B-4

## 目標
`AuthController.Logout` 目前使用 `ShouldBindJSON`，需改為統一的 `validator.ValidateRequest`。

## 背景
`ShouldBindJSON` 在 binding 失敗時不會自動回傳標準錯誤格式；`ValidateRequest` 是系統統一入口，能確保錯誤格式與其他 Controller 一致。

## 注意
前端 Logout 已決議改為從 Header 讀取 token（REQ-020 F 討論決議），因此 Logout 的 Request Body 可能為空。需確認 Logout DTO 是否應為空結構體，並測試 ValidateRequest 對空 body 的行為。

## 步驟
- [x] 讀取 `controllers/auth_controller.go` 確認 Logout 函式現況
- [x] 讀取對應 DTO（LogoutRequest 有 `Token string binding:required`）
- [x] 確認 F-6 決議：前端從 Header 送 token，body 不需要
- [x] 修正 Logout：移除 body binding，改從 `Authorization: Bearer <token>` header 提取；刪除 `LogoutRequest` DTO

## Result
完成（2026-05-24）。
- `dto/auth_request.go`：移除 `LogoutRequest` struct（前端已改為 Header 送 token）
- `controllers/auth_controller.go`：Logout 改為從 `Authorization` header 提取 token，缺少或格式錯誤時回 status -5；移除 body binding
