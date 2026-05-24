# TASK-041: 建立共用 Footer 元件

**狀態**：完成
**需求**：REQ-016
**Assignee**：Frontend-Agent
**Dependencies**：無

## 說明
建立 `src/components/Footer.vue`，使用 Bootstrap 5 footer 樣式，包含「檢查後端狀態」按鈕。點擊後呼叫 `GET /api/v1/health`，以 `alert` 顯示結果。

## 步驟
- [x] 新增 `src/components/Footer.vue`
- [x] 加入「檢查後端狀態」按鈕，點擊呼叫 `apiClient.get('/v1/health')`
- [x] 成功（HTTP 200）：`alert('✅ 後端狀態正常')`
- [x] 失敗（網路錯誤或非 200）：`alert('❌ 後端無法連線')`

## Result
- **結論**：`src/components/Footer.vue` 建立完成，含 checking 狀態防連點，position sticky 固定於頁底。
- **時間**：2026-05-24
