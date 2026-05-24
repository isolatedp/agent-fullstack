# REQ-015: 修正前端渲染失敗與 HMR 無效問題

**來源**：CLI 直接需求（2026-05-24）
**觸發**：REQ-014 執行後實測發現

## 問題一：前端頁面無法渲染

**根源**：
- `Navbar.vue` 在 `<script setup>` 頂層呼叫 `useUserStore()`，但 Home 與 Login 入口點未安裝 Pinia，導致「No active Pinia」錯誤
- `main.scss`（Bootstrap）未在任何入口點 import，樣式完全未載入

**影響範圍**：`src/main.ts`、`src/pages/login/main.ts`、`src/admin/main.ts`

## 問題二：Login 頁面跑版

**根源**：`.login-page` 的 scoped CSS 使用 `display: flex` 覆蓋 Bootstrap `.container`，加上 Navbar 加入後高度計算錯誤。

**影響範圍**：`src/pages/login/Login.vue`

## 問題三：HMR 無效

**根源**：
- `hmr.clientPort` 未設定：瀏覽器從 Nginx port 80 進入，HMR WebSocket 卻嘗試連 Vite port 3000
- Windows host 上 Docker volume 不觸發 inotify，需改用 polling 監聽

**影響範圍**：`agent-fullstack-frontend/code/vite.config.ts`
