# TASK-036: 實作 Logout 功能（頁面 + Navbar 按鈕）

**狀態**：完成
**需求**：REQ-014
**Assignee**：Frontend-Agent
**Dependencies**：TASK-034

## 說明
實作兩個登出入口：
1. Admin SPA 的 `/logout` 路由頁面（自動執行登出流程）
2. Navbar 的 Logout 按鈕（點擊後執行登出流程）

登出流程：呼叫 `POST /api/v1/auth/logout` → `clearAuth()` → `window.location.href = '/login.html'`

## 步驟
- [x] 新增 `src/admin/views/Logout.vue`：`onMounted` 執行登出流程，顯示「登出中...」提示
- [x] 在 `src/admin/router/index.ts` 新增 `/logout` 路由
- [x] `src/components/Navbar.vue` admin 模式 Logout 按鈕邏輯已於 TASK-033 提前實作（現況核對確認，跳過重工）

## Result
- **結論**：`Logout.vue` 建立完成，`/logout` 路由已註冊，Navbar 按鈕邏輯已就緒。兩個登出入口均可用。
- **時間**：2026-05-24
