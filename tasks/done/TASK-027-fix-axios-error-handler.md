# 任務：TASK-027-修正 Axios Error Handler 訊息提取

**狀態**：待執行
**需求**：REQ-011
**執行者**：Frontend-Agent
**依賴**：無

**說明**：修改 `src/api/index.ts` 的 interceptor error handler，從 `error.response.data.message` 提取後端回傳的錯誤訊息，取代目前直接丟出原始 Axios error 的行為。

## 步驟：
- [x] 修改 `api/index.ts` error handler：提取 `error.response?.data?.message`，若無則 fallback 至 `error.message`
- [x] 確認 `Login.vue` 的 catch block 中 `err.message` 能正確顯示後端訊息（不需改 Login.vue，驗證邏輯即可）
- [x] 執行 `docker compose build agent-fullstack-frontend` 確認建置無錯誤

## Result：
- 前端建置成功，Axios error handler 已正確從 `error.response?.data?.message` 提取後端錯誤訊息。
- 完成時間：2026-05-24
