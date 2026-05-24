# REQ-010：前端登入頁串接後端 API

**來源**：使用者 CLI 請求
**日期**：2026-05-24

## 問題描述
前端登入頁（`login.html`）表單送出後僅執行 `console.log`，未實際呼叫後端 API。使用者無法透過前端畫面驗證後端是否正常運作。

## 目標
將 `Login.vue` 的 `handleLogin` 函數接上後端 `POST /api/v1/auth/login`，使登入流程完整可用，並作為前端驗證後端的入口。

## 技術需求
- 呼叫 `POST /api/v1/auth/login`，payload：`{ username, password }`
- 登入成功（status: 1）：將 token 存入 `localStorage`，跳轉至 `/admin.html`
- 登入失敗（status: 0）：在表單下方顯示錯誤訊息
- 請求期間按鈕顯示 loading 狀態，防止重複送出
- 使用既有的 `src/api/index.ts` Axios 封裝

## 驗收標準
- [ ] 使用 `super_admin` / `pwd1234@` 可成功登入並跳轉至 `/admin.html`
- [ ] 輸入錯誤帳密時，畫面顯示錯誤訊息
- [ ] 重新建置前端映像檔（`docker compose build agent-fullstack-frontend`）無錯誤
