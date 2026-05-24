# TASK-053: 新增 Response DTO

- **Assignee**: Backend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / B-8

## 目標
新增 Response DTO，解耦 DB schema 與 API 契約。Controller 負責將 ORM 實體轉換為 DTO 後回傳。

## 新增檔案

### `dto/user_response.go`
```go
type UserResponse struct {
    ID       uint           `json:"id"`
    Username string         `json:"username"`
    Email    string         `json:"email"`
    Roles    []RoleResponse `json:"roles"`
}
```

### `dto/role_response.go`
```go
type RoleResponse struct {
    ID          uint     `json:"id"`
    RoleName    string   `json:"role_name"`
    Permissions []string `json:"permissions"`
}
```

## 步驟
- [x] 讀取 `dto/` 目錄現有檔案，確認命名慣例
- [x] 讀取 `models/rbac_models.go`，確認 User/Role/Permission 結構
- [x] 建立 `dto/user_response.go`（含 `ToUserResponse` 轉換函式）
- [x] 建立 `dto/role_response.go`（含 `ToRoleResponse` 轉換函式）
- [x] 確認 `controllers/user_controller.go`：Get 方法直接傳 `*models.User`
- [x] 改用 `dto.ToUserResponse(user)` 轉換後回傳

## Result
完成（2026-05-24）。
- 新增 `dto/role_response.go`：`RoleResponse{id, role_name, permissions[]}`，`ToRoleResponse` 將 Permission.FeatureName 展為字串陣列
- 新增 `dto/user_response.go`：`UserResponse{id, username, email, roles[]}`，`ToUserResponse` 轉換含 Roles 的 User
- `user_controller.go` Get：改為 `dto.ToUserResponse(user)` 回傳，不再直接暴露 ORM 實體
