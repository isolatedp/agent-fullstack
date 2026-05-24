# 任務：TASK-028-登入頁新增後端健康狀態檢查

**狀態**：廢棄
**需求**：REQ-011
**執行者**：Frontend-Agent
**依賴**：TASK-027

**說明**：在 `Login.vue` 的 `onMounted` 中呼叫 `GET /api/v1/health`，若後端不可用則在登入頁顯示提示訊息，讓使用者在輸入帳密前即可得知連線狀態。

## 步驟：
- [ ] 在 `Login.vue` 引入 `onMounted`，新增 `backendOffline` ref 狀態
- [ ] `onMounted` 中呼叫 `apiClient.get('/v1/health')`，失敗時將 `backendOffline` 設為 `true`
- [ ] 在 template 新增警告提示區塊（Bootstrap `alert-warning`），`v-if="backendOffline"` 時顯示「後端服務目前無法連線，請稍後再試。」
- [ ] 執行 `docker compose build agent-fullstack-frontend` 確認建置無錯誤

## Result：
- **結論**：由使用者決議廢棄，不執行。
- **時間**：2026-05-24
