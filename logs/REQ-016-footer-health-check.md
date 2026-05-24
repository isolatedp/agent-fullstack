# REQ-016: 新增共用 Footer 與後端健康狀態檢查

**來源**：CLI 直接需求（2026-05-24）

## 需求說明

在所有頁面加入共用 Footer，Footer 內包含一個「檢查後端狀態」按鈕，點擊後呼叫 `GET /api/v1/health`，以 `alert` 彈窗顯示結果：
- 成功：`alert("後端狀態正常")` 或類似提示
- 失敗：`alert("後端無法連線")` 或類似提示

## 技術規格
- 建立共用元件 `src/components/Footer.vue`（Bootstrap 5 footer）
- 按鈕點擊呼叫 `apiClient.get('/v1/health')`，依回應狀態決定 alert 內容
- 整合至所有頁面（Home、Login、Admin SPA）

## 影響範圍
- 新增 `src/components/Footer.vue`
- `src/pages/home/Home.vue`
- `src/pages/login/Login.vue`
- `src/admin/App.vue`
