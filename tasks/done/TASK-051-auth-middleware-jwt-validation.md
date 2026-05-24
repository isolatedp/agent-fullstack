# TASK-051: AuthMiddleware 實作 JWT 驗證

- **Assignee**: Backend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / B-5

## 目標
`auth_middleware.go` 目前只檢查 Header 非空，需實作完整 JWT 驗證流程。

## 驗證流程
1. 從 `Authorization: Bearer <token>` 提取 token
2. `JWTService.ParseToken` 驗證簽名與到期時間
3. `TokenService.HashToken` → 查 DB（防止登出後重用已失效 token）
4. 驗證通過後：`c.Set("userID", claims.UserID)`
5. 任一步驟失敗：回傳 `status -5`，`c.Abort()`

## 受影響檔案
- `core/middleware/auth_middleware.go`
- 可能需確認 `services/jwt_service.go`、`services/token_service.go` 的現有介面

## 步驟
- [x] 讀取 `core/middleware/auth_middleware.go`
- [x] 讀取 `services/jwt_service.go`（ParseToken: `(*Claims, error)`）
- [x] 讀取 `services/token_service.go`（HashToken: `(string) string`）
- [x] 讀取 `repositories/token_repository.go`（GetByHash: `(*UserToken, InternalResponse)`）
- [x] 實作完整 JWT 驗證流程
- [x] 確認錯誤回傳格式符合 ApiResponse（status -5）

## Result
完成（2026-05-24）。`auth_middleware.go` 實作完整流程：
1. `strings.HasPrefix` 提取 Bearer token
2. `jwtService.ParseToken` 驗證簽名與到期
3. `tokenService.HashToken` + `tokenRepo.GetByHash` 查 DB 防 revoked token
4. 通過後 `c.Set("userID", claims.UserID)`
5. 任一失敗：status -5 + `c.Abort()`
服務在 middleware factory 初始化一次，不每 request 重建。
