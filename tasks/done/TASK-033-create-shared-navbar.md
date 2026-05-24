# TASK-033: 建立共用 Navbar 元件

**狀態**：完成
**需求**：REQ-014
**Assignee**：Frontend-Agent
**Dependencies**：無

## 說明
建立 `src/components/Navbar.vue`，支援兩種模式透過 props 切換：
- `public` 模式：Brand + Home 連結 + Login 連結
- `admin` 模式：Brand + Dashboard 連結 + Logout 按鈕（右側）

使用 Bootstrap 5 `navbar` 元件。

## 步驟
- [x] 新增 `src/components/Navbar.vue`
- [x] 定義 props：`mode: 'public' | 'admin'`，預設 `'public'`
- [x] public 模式 template：navbar-brand + nav-link 指向 `/`（index.html）與 `/login.html`
- [x] admin 模式 template：navbar-brand + nav-link 指向 `/admin.html`（Dashboard）+ Logout 按鈕（含完整 handleLogout 邏輯，提前實作避免 TASK-036 重工）

## Result
- **結論**：`src/components/Navbar.vue` 建立完成，Bootstrap 5 navbar，props mode 切換 public/admin，admin 模式 Logout 按鈕已包含完整邏輯。
- **時間**：2026-05-24
