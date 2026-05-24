# 任務：TASK-026-前端登入頁串接後端 API

**狀態**：待執行
**需求**：REQ-010
**執行者**：Frontend-Agent
**依賴**：無

**說明**：修改 `Login.vue`，將表單送出動作接上後端 `POST /api/v1/auth/login`，完成完整登入流程。

## 步驟：
- [x] 在 `Login.vue` 中引入 `src/api/index.ts` 的 `apiClient`，定義登入 API 呼叫函數。
- [x] 新增 `loading` 與 `errorMessage` 響應式狀態，分別控制按鈕狀態與錯誤提示。
- [x] 實作 `handleLogin`：呼叫 API，成功時將 token 存入 `localStorage` 並跳轉 `/admin.html`，失敗時顯示錯誤訊息。
- [x] 更新 template：按鈕於 loading 時顯示「Logging in...」且禁用，表單下方顯示錯誤訊息區塊。
- [x] 執行 `docker compose build agent-fullstack-frontend` 確認建置無錯誤。

## 結果：
完成於 2026-05-24。修改 `Login.vue`：引入 `apiClient`，新增 `loading`/`errorMessage` 響應式狀態，實作非同步 `handleLogin` 呼叫 `POST /api/v1/auth/login`，成功時存 token 至 `localStorage` 並跳轉 `/admin.html`，失敗時顯示錯誤訊息。`docker compose build` 成功，73 個模組轉換無錯誤。前端容器已重新部署。
