# TASK-052: RoleMiddleware 實作 Permission 查驗

- **Assignee**: Backend-Agent
- **Dependencies**: TASK-051
- **Source**: REQ-020 / B-6

## 目標
`role_middleware.go` 目前是空 stub（只呼叫 `c.Next()`），需實作 RBAC Permission 查驗。

## 查驗流程
1. 從 `c.Get("userID")` 取出 userID（由 AuthMiddleware 注入）
2. 查詢該 User 的所有 Roles
3. 查詢各 Role 的所有 Permissions
4. 比對 `requiredRole`（middleware 參數）
5. 無符合權限：回傳 `status -5`，`c.Abort()`

## 受影響檔案
- `core/middleware/role_middleware.go`
- 確認 `repositories/` 是否有 GetUserRoles、GetRolePermissions 方法

## 步驟
- [x] 讀取 `core/middleware/role_middleware.go`
- [x] 讀取 `repositories/user_repository.go`（已有 `GetWithRoles` 方法，可直接使用）
- [x] 確認 RBAC model：User many2many Role（role_name），Role many2many Permission
- [x] 實作 RoleMiddleware 查驗邏輯
- [x] 確認 Router 中 RoleMiddleware 傳入 requiredRole 字串

## Result
完成（2026-05-24）。`role_middleware.go` 實作完整流程：
1. 從 Context 取 `userID`（uint），不存在或型別錯誤 → -5
2. `userRepo.GetWithRoles` 查詢含 Roles 的 User
3. 遍歷 `user.Roles`，比對 `Role.RoleName == requiredRole`
4. 找到 → `c.Next()`；找不到 → 403 + status -5 + `c.Abort()`
userRepo 在 middleware factory 初始化一次，避免每 request 重建。
