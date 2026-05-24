# TASK-043: Footer 改用 Bootstrap Alert 元件

**狀態**：完成
**需求**：REQ-017
**Assignee**：Frontend-Agent
**Dependencies**：無

## 步驟
- [x] 移除 `Footer.vue` 中的 `window.alert()` 呼叫
- [x] 加入 `alertMessage` 與 `alertType` 響應式狀態
- [x] 健康檢查成功：alertType='success'，alertMessage='後端狀態正常'
- [x] 健康檢查失敗：alertType='danger'，alertMessage='後端無法連線'
- [x] Template 加入 Bootstrap alert，含關閉按鈕（`@click="alertMessage = ''"` 清除訊息）

## Result
- **結論**：Footer 健康狀態改以 Bootstrap alert 元件顯示，可手動關閉，無 scoped CSS 殘留。
- **時間**：2026-05-24
