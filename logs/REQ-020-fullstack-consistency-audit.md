# REQ-020: 全端一致性審查修正

**來源**：CLI 討論決議（2026-05-24）

## 後端修正（8 項）

### B-1 Status 碼文件修正
- 定義：`1`=成功、`0`=預料內失敗、`-5`=權限/未登入、`-9`=未預料系統錯誤、`2`=提醒
- 回傳層前攔截的失敗一律用 `0`，不透露系統內部狀態
- **僅修正 project_memory 文件，程式碼現行正確**

### B-2 Repository 回傳模式統一
- 統一為模式 B：有資料回傳用 `(entity, InternalResponse)`，無資料（Create/Update/Delete）只回 `InternalResponse`
- 消除模式 A（資料塞進 Data）與模式 C（兩者並存）

### B-3 Login / Refresh token 不再重複放置
- Logic 層 `InternalResponse.Data` 留 nil
- Controller 層自行將 token 組入 `NewInternalResponse(true, msg, token)` 後回傳

### B-4 Logout 改用 `ValidateRequest`
- `AuthController.Logout` 的 `ShouldBindJSON` 改為 `validator.ValidateRequest`

### B-5 AuthMiddleware 實作 JWT 驗證
1. 取出並解析 `Authorization: Bearer <token>` header
2. `JWTService.ParseToken` 驗證簽名與到期時間
3. `TokenService.HashToken` + DB 查驗（防登出後重用）
4. 驗證通過後將 `userID` 寫入 `c.Set("userID", claims.UserID)`

### B-6 RoleMiddleware 實作 Permission 查驗
- 依賴 B-5（需先有 userID）
- 從 Context 取 userID → 查 User Roles → 查 Role Permissions → 比對 requiredRole
- 無權限回 `-5` + `c.Abort()`

### B-7 Refresh Controller 補回傳 token
- `_ = newToken` 改為正確組裝回應（與 B-3 對稱）

### B-8 新增 Response DTO
- 新增 `dto/user_response.go`：`UserResponse{id, username, email, roles}`
- 新增 `dto/role_response.go`：`RoleResponse{id, roleName, permissions}`
- Controller 負責將 ORM 實體轉換為 Response DTO，解耦 DB schema 與 API 契約

## 前端修正（3 項）

### F-1 Login.vue import path 修正
- `../../api/index` 改為 `@/api/index`，統一使用 alias 路徑

### F-2 Axios 攔截器 -5 處理補完
- `-5` case 目前只 `removeItem('auth_token')`，需補上 `removeItem('user_role')`
- 或改呼叫 `userStore.clearAuth()` 確保所有認證狀態一併清除

### F-3 Login 成功改用 userStore.setToken()
- 目前 `localStorage.setItem('auth_token', result.data)` 繞過 store
- 改為 `userStore.setToken(result.data)` 走統一狀態管理路徑

## TODO（暫緩，待後端 API 就緒）
- **F-4**：user_role 設定 — 待後端 `GET /api/v1/users/me` 實作後，Login 成功呼叫 `/me` 並 `userStore.setRole()`
- **F-6**：Dashboard 統計 — 待後端統計 API 實作

## 影響範圍

### 後端
- `dto/`：新增 response DTO 檔案
- `controllers/auth_controller.go`
- `controllers/user_controller.go`
- `core/middleware/auth_middleware.go`
- `core/middleware/role_middleware.go`
- `logics/auth_logic.go`
- `repositories/`（視模式 B 統一程度）

### 前端
- `src/pages/login/Login.vue`
- `src/api/index.ts`
