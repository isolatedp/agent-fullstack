# REQ-018: Footer 健康狀態改用 Bootstrap Toast 通知

**來源**：CLI 直接需求（2026-05-24）

## 需求說明
將 Footer 的健康狀態結果從 inline Bootstrap alert 改為 Toast 彈窗形式：
- 畫面右下角浮現 Toast
- 含關閉按鈕（手動關閉）
- 設定秒數後自動關閉（建議 4 秒）
- 成功：綠色（bg-success text-white）
- 失敗：紅色（bg-danger text-white）

## 技術方案
使用 Bootstrap Toast CSS 類別 + Vue 響應式控制顯示，不依賴 Bootstrap JS：
- `v-if` 控制 Toast 顯示 / 隱藏
- `setTimeout` 實現自動關閉
- 關閉按鈕直接清除狀態

## 影響範圍
- `src/components/Footer.vue`
