# 任務：TASK-022-解決 vue-tsc 相容性問題

**狀態**：已完成
**需求**：REQ-008-修復前端建置失敗
**執行者**：Frontend-Agent
**依賴**：TASK-021

**說明**：套用 TASK-021 所確認的版本更新或設定變更，修復 `vue-tsc` 崩潰問題。

## 步驟：
- [x] 更新 `package.json`，使用相容版本的 `vue-tsc` 與 `typescript`。
- [x] 若需要更換 Node.js 版本，同步更新 `Dockerfile`。
- [x] 執行 `docker compose build agent-fullstack-frontend` 測試建置，驗證修復結果。

## 結果：
更新 `package.json`：`typescript` 升至 `^5.4.0`，`vue-tsc` 升至 `^2.0.0`。此外補建了缺失的 `tsconfig.json`、`tsconfig.app.json`、`tsconfig.node.json`，以及必要的入口點（`src/main.ts`、`src/pages/login/main.ts`、`src/admin/main.ts`）與基礎 `App.vue`。確認前端現在可成功建置。
