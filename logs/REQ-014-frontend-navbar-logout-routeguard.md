# REQ-014: 前端 Navbar、Logout 功能與 Admin 路由守衛

**來源**：CLI 直接需求（2026-05-24）

## 需求一：全頁共用 Navbar

**問題**：目前各頁面無統一導覽列，使用者無法快速在頁面間移動。

**預期行為**：
- 建立共用元件 `src/components/Navbar.vue`（Bootstrap 5 navbar）
- **公開頁**（Home、Login）：顯示 Brand + Home 連結 + Login 連結，不顯示 Logout
- **Admin SPA**：顯示 Brand + Dashboard 連結 + Logout 按鈕（右側）
- 三個頁面的 App / 根元件各自引入此 Navbar

**影響範圍**：
- 新增 `src/components/Navbar.vue`
- `src/pages/home/Home.vue`
- `src/pages/login/Login.vue`
- `src/admin/` 的 App.vue（或主佈局元件）

---

## 需求二：Logout 功能

**問題**：目前無任何登出入口，使用者無法主動結束 session；後端 token 也不會被撤銷。

**預期行為**：
1. **Navbar Logout 按鈕**（Admin）：點擊後呼叫 `POST /api/v1/auth/logout`（帶 Bearer token），呼叫 Pinia store 的 `clearAuth()`，導回 `login.html`
2. **`/logout` 路由**（Admin SPA）：進入後自動執行相同流程（呼叫 API → clearAuth → 導回），可供程式內部直接導向

**影響範圍**：
- `src/admin/router/index.ts`（新增 `/logout` 路由）
- 新增 `src/admin/views/Logout.vue`
- `src/components/Navbar.vue`（Logout 按鈕邏輯）

---

## 需求三：Admin 路由守衛

**問題**：`admin.html` 目前無任何身份驗證檢查，未登入使用者可直接存取所有 Admin 頁面。

**預期行為**：在 `src/admin/router/index.ts` 加入全域 `beforeEach` 守衛，檢查 `localStorage.getItem('auth_token')`，若不存在則立即導向 `login.html`（`window.location.href`）。

**影響範圍**：
- `src/admin/router/index.ts`

---

## 技術背景
- Bootstrap 5 已引入，無需額外安裝
- Pinia store (`src/store/user.ts`) 已有 `clearAuth()` 方法
- 後端 `POST /api/v1/auth/logout` 已存在，需帶 `Authorization: Bearer <token>` header
- Axios interceptor 已在 `src/api/index.ts` 自動附加 token header
