# TASK-038: 修正入口點缺少 Pinia 與 SCSS 引入

**狀態**：完成
**需求**：REQ-015
**Assignee**：Frontend-Agent
**Dependencies**：無

## 說明
REQ-014 執行後，Home 與 Login 頁面無法渲染：`Navbar.vue` 頂層呼叫 `useUserStore()` 但入口點未安裝 Pinia；Bootstrap 樣式因 `main.scss` 未 import 而完全消失。

## 步驟
- [x] `src/main.ts`：加入 `createPinia()` 與 `import './assets/scss/main.scss'`
- [x] `src/pages/login/main.ts`：加入 `createPinia()` 與 `import '@/assets/scss/main.scss'`
- [x] `src/admin/main.ts`：加入 `import '@/assets/scss/main.scss'`（Pinia 已存在）

## Result
- **結論**：三個入口點均已安裝 Pinia 並引入 Bootstrap SCSS，頁面渲染恢復正常。
- **時間**：2026-05-24
