# TASK-045: Footer 健康狀態改用 Bootstrap Toast

**狀態**：完成
**需求**：REQ-018
**Assignee**：Frontend-Agent
**Dependencies**：無

## 步驟
- [x] 移除 inline alert 區塊
- [x] 加入 Toast 容器，使用 Bootstrap `.toast-container.position-fixed.bottom-0.end-0`
- [x] `v-if="showToast"` 控制顯示，`toastType` 控制 bg-success / bg-danger
- [x] 健康檢查完成後開啟 Toast，4 秒後自動關閉（`TOAST_DURATION = 4000`）
- [x] 關閉按鈕清除 timer 並立即隱藏；重複點擊檢查會重置 timer

## Result
- **結論**：Bootstrap Toast 實作完成，純 Vue 響應式控制，不依賴 Bootstrap JS。右下角浮現，4 秒自動關閉，可手動提前關閉。
- **時間**：2026-05-24
