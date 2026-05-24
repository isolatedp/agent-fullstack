# 專案記憶：Agent Fullstack

## 當前狀態
- **階段**：完成 — 所有已知問題已解決，系統穩定運行中。
- **總體目標**：生產就緒的全端骨架，包含前端（Vue 3）、後端（Go/Gin）及 Nginx 反向代理，全部透過 Docker Compose 容器化。

## 架構

### 前端
- Vue 3（Composition API）、Pinia、Vue Router、Bootstrap 5
- 混合式 MPA/SPA：`index.html`（首頁）、`login.html`（登入頁）、`admin.html`（管理 SPA）
- 每個入口點各自安裝 Pinia 並引入 `main.scss`
- 共用元件：`src/components/Navbar.vue`（public/admin 雙模式）、`src/components/Footer.vue`（含後端健康狀態 Toast）
- 全站 flex column 佈局（`min-vh-100` + `flex-grow-1`），Footer 自然置底
- 透過 Axios 攔截器實作 JWT 認證
- 標準狀態碼：`1`（成功）、`0`（預料內失敗，不透露內部狀態）、`-5`（權限不足／未登入）、`-9`（未預料系統錯誤）、`2`（提醒）

### 後端
- Go + Gin + GORM + SQLite
- 深層架構：`core` → `router` → `controllers` → `logics` → `repositories` → `models` → `services`
- `dto` 套件：將 Request/Response DTO 與 ORM 實體分離
- `core/validator`：泛型驗證層（Go generics），在 controller 前處理 JSON binding
- `core/seed`：資料庫種子資料邏輯（自動 migrate + `super_admin` / `pwd1234@`）
- RBAC：多對多 User ↔ Role ↔ Permission
- JWT 存入 DB 並追蹤 IP 以進行 session 驗證

### 基礎設施
- 全域 Nginx 反向代理，對外埠號 80
- 每個元件各有獨立的 `docker/docker-compose.local.yml` 供隔離開發使用
- SQLite 持久化於 `agent-fullstack-backend/docker/storage/`
- 專案根目錄的 `Makefile` 支援 `make up / down / backend-up / frontend-up`

## 已完成工作

### REQ-001：目錄結構
- 每個元件採用 `code/`（原始碼）與 `docker/`（環境設定）分離的 Monorepo 結構。

### REQ-002：全端樣板
- 前端 MPA/SPA 骨架；後端分層架構，已實作 RBAC 與種子資料。

### REQ-003：Agent OS 規範補齊
- 為所有早期任務檔案補齊 Assignee、Dependencies 與 Result 元資料。

### REQ-004：Makefile
- `make up/down/backend-up/frontend-up` 全部正常運作。

### REQ-005：Docker 建置上下文修正
- 統一 `build.context` 至專案根目錄；同步更新所有 Dockerfile 中的 `COPY` 路徑。

### REQ-006：後端建置依賴修正
- 解決 `core` ↔ `repositories` 循環匯入問題，將 `InternalResponse` 移至 `dto` 套件。
- 將種子邏輯移至 `core/seed/seed.go`。
- 在臨時容器內執行 `go mod tidy` 以產生 `go.mod` / `go.sum`。

### REQ-007：後端架構重構
- 建立 `dto` 套件；`models` 現在僅包含 ORM 實體。
- 實作泛型 `core/validator`，提供一致性錯誤回應。
- 引入 `TokenService`，將雜湊邏輯從 `AuthLogic` 中分離。

### REQ-008：前端建置修正
- 將 `vue-tsc` 從 1.8 升級至 2.x，`typescript` 從 5.2 升級至 5.4，解決崩潰問題。
- 建立缺少的 `tsconfig.json`、`tsconfig.app.json`、`tsconfig.node.json` 及進入點。

### REQ-009：執行階段部署修正
- **TASK-024**：修正後端 Dockerfile — 將 `CGO_ENABLED=0` 改為 `CGO_ENABLED=1`，並在建置階段加入 `gcc musl-dev`。
- **TASK-025**：完整系統驗證 — 三個容器全部 `Up`，`GET /api/v1/health` → `{"status":1,"message":"OK"}`。

### REQ-011：前端錯誤處理
- 修正 Axios 錯誤攔截器，改為提取 `error.response?.data?.message`，並以 `error.message` 作為回退。

### REQ-012：開發流程改善
- **TASK-029**：後端 Air 熱重載（`Dockerfile.dev` + `.air.toml`，CGO_ENABLED=1，golang:1.25-alpine）。
- **TASK-030**：前端 Vite dev 容器化（`Dockerfile.dev` + `vite.config.ts` host/port 設定）。
- **TASK-031**：後端 Dockerfile layer 快取優化（先 `go.mod/go.sum` 再原始碼）。
- **TASK-032**：`docker-compose.dev.yml` + `nginx.conf.dev`（WebSocket HMR headers）+ `make dev-up/dev-down`。

**開發流程**：`docker compose -f docker-compose.dev.yml up --build -d` → 編輯 `.go` → Air 5 秒重建；編輯 `.vue/.ts` → HMR 即時更新。

### REQ-014：前端 Navbar、Logout 功能與 Admin 路由守衛
- **TASK-033**：建立共用 `src/components/Navbar.vue`（Bootstrap 5，`mode: 'public' | 'admin'` props）。
- **TASK-034**：修正 Admin SPA 根架構 — 建立 `src/admin/App.vue`，補上 Pinia + router 掛載（原本直接 mount Dashboard）。
- **TASK-035**：修正 Home 入口點（原本 mount placeholder `App.vue`）；Home / Login 整合 Navbar。
- **TASK-036**：實作 Logout — `Logout.vue`、`/logout` 路由、Navbar 按鈕（POST logout → clearAuth → 導回 login.html）。
- **TASK-037**：Admin 路由守衛 — `beforeEach` 無 token 導回 `/login.html`；`/logout` 路由排除。

### REQ-015：修正前端渲染失敗與 HMR 無效
- **TASK-038**：三個入口點補上 `createPinia()` 與 `main.scss` import（原本完全缺失導致崩潰）。
- **TASK-039**：修正 Login 頁面跑版（scoped flex 與 Bootstrap 衝突，改用 utility class）。
- **TASK-040**：修正 Vite HMR — 加入 `watch.usePolling: true`（Windows volume）與 `hmr.clientPort: 80`（Nginx 代理）。

### REQ-016：共用 Footer 與後端健康狀態檢查
- **TASK-041**：建立 `src/components/Footer.vue`，含「檢查後端狀態」按鈕，呼叫 `GET /api/v1/health`。
- **TASK-042**：Footer 整合至 Home、Login、Admin 三個頁面。

### REQ-017：Footer 改善 — Bootstrap Toast 置底佈局
- **TASK-043**：Footer 健康狀態改用 Bootstrap Toast 元件（`alert-success` / `alert-danger`，純 Vue 控制，不依賴 Bootstrap JS）。
- **TASK-044**：全站 flex column 置底佈局 — `d-flex flex-column min-vh-100` + `flex-grow-1`，內容不足一頁時 Footer 貼底，超過則自然延伸。

### REQ-018：Footer Toast 改為彈窗通知
- **TASK-045**：改用 Bootstrap Toast CSS + Vue 響應式實作彈窗通知：右下角浮現（後調整為右上角）、4 秒自動關閉、手動關閉按鈕，重複點擊重置計時器。

### REQ-019：Toast 位置調整
- **TASK-046**：Toast 顯示位置從右下角改為視窗右上角（`bottom-0` → `top-0`）。

### REQ-020：全端一致性審查修正
- **TASK-047**：Status 碼文件修正（`project_memory.md` 規格對齊）。
- **TASK-048**：Repository 回傳模式統一 — 四個 repo 共 15 處 `InternalResponse.Data` 改為 `nil`，entity 由第一回傳值提供。
- **TASK-049**：Login/Refresh token 去重複 — Logic 層 Data 清 nil，Controller 層自行組回應；Refresh `_ = newToken` 修正。
- **TASK-050**：Logout 改從 `Authorization` header 讀取 token，移除 body binding 與 `LogoutRequest` DTO。
- **TASK-051**：AuthMiddleware 實作完整 JWT 驗證（ParseToken + DB revoke check + `c.Set("userID")`）。
- **TASK-052**：RoleMiddleware 實作 RBAC 查驗（依賴 TASK-051 注入的 userID，比對 Role.RoleName）。
- **TASK-053**：新增 `dto/user_response.go`、`dto/role_response.go`，解耦 ORM 實體與 API 契約；UserController.Get 改用 DTO。
- **TASK-054**：前端修正 — Login.vue import path 改 `@/api/index`、改用 `userStore.setToken()`；api/index.ts -5 interceptor 補 `user_role` 清除。

## 已知注意事項
- `docker-compose.yaml` 含有過時的 `version` 屬性（無害警告，可移除）。
- Gin 目前以 `debug` 模式運行；正式部署前請切換為 `release` 模式（在 `.env` 設定 `GIN_MODE=release`）。
- `[WARNING] You trusted all proxies` — 若公開部署，請在 router 設定 `r.SetTrustedProxies(...)`。
- Bootstrap SCSS 編譯時會產生大量 `color-functions` deprecation warning（Bootstrap 5.3 + 新版 Sass 相容性），屬無害警告。
- Bootstrap JS 未引入，navbar collapse 在手機版不作動（目前僅桌面版使用）。

## 待辦事項
無開放需求。等待新的 inbox 項目。
