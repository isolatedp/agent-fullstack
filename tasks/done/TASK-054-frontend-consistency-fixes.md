# TASK-054: 前端一致性修正

- **Assignee**: Frontend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / F-1, F-2, F-3

## 目標
修正三項前端一致性問題：import path、-5 攔截器清除、Login 改用 store。

## F-1：Login.vue import path
- 檔案：`src/pages/login/Login.vue`
- 將 `'../../api/index'` 改為 `'@/api/index'`

## F-2：Axios 攔截器 -5 補完 user_role 清除
- 檔案：`src/api/index.ts`
- `-5` case 目前只 `removeItem('auth_token')`
- 改為呼叫 `userStore.clearAuth()`，確保 `auth_token` 與 `user_role` 一併清除
- 注意：需在攔截器中取得 userStore，但攔截器是模組層級程式碼；使用 `useUserStore()` 需確認 Pinia 已初始化
- 若有 circular dependency 問題，直接 `localStorage.removeItem('auth_token'); localStorage.removeItem('user_role')` 亦可

## F-3：Login 成功改用 userStore.setToken()
- 檔案：`src/pages/login/Login.vue`
- `localStorage.setItem('auth_token', result.data)` 改為 `userStore.setToken(result.data)`
- 確認 `useUserStore()` 已在 setup 中呼叫

## 步驟
- [x] 讀取 `src/pages/login/Login.vue`
- [x] 修正 F-1：`'../../api/index'` → `'@/api/index'`
- [x] 修正 F-3：import `useUserStore`，`localStorage.setItem` → `userStore.setToken(result.data)`
- [x] 讀取 `src/api/index.ts`
- [x] 修正 F-2：-5 case 補 `localStorage.removeItem('user_role')`（避免 store 循環依賴，直接操作 localStorage）

## Result
完成（2026-05-24）。
- `Login.vue`：`import apiClient from '@/api/index'`；新增 `useUserStore()`；`localStorage.setItem` 改 `userStore.setToken(result.data)`
- `api/index.ts`：-5 case 補 `localStorage.removeItem('user_role')`，auth 狀態完整清除
