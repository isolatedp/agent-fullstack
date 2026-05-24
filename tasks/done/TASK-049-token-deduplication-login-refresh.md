# TASK-049: Login / Refresh token 去除重複放置

- **Assignee**: Backend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / B-3, B-7

## 目標
解決 token 同時存在 Logic 回傳值與 `InternalResponse.Data` 的重複問題，並修正 Refresh Controller 遺失回傳 token。

## 修正內容

### B-3：auth_logic.go
- `AuthLogic.Login` 目前回傳 `(string, InternalResponse)` 且 token 同時放在兩處
- 修正為：Logic 層只負責業務邏輯，`InternalResponse.Data` 設為 nil
- Controller 層自行取 string token 組入最終回應

### B-7：auth_controller.go (Refresh)
- `_ = newToken` 修正為正確組裝並回傳 token（與 Login 對稱）

## 步驟
- [x] 讀取 `logics/auth_logic.go`
- [x] 修正 `Login` 函式：`InternalResponse.Data` 改為 nil
- [x] 讀取 `controllers/auth_controller.go`
- [x] 確認 Login Controller 正確從 Logic 取 token 並組回應
- [x] 修正 Refresh Controller：`_ = newToken` 改為組裝並回傳 token

## Result
完成（2026-05-24）。
- `auth_logic.go`：Login、RefreshToken 兩函式的 `InternalResponse.Data` 改為 `nil`
- `auth_controller.go`：Login 改為 `token, resp :=`，成功時以 `NewInternalResponse(true, resp.Message, token)` 組回應
- `auth_controller.go`：Refresh 移除 `_ = newToken`，改以 `NewInternalResponse(true, resp.Message, newToken)` 組回應
