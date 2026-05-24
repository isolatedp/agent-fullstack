# REQ-017: Footer 改善 — Bootstrap Alert 與置底佈局

**來源**：CLI 直接需求（2026-05-24）

## 需求一：改用 Bootstrap Alert 元件

將 `Footer.vue` 中的原生 `window.alert()` 改為 Bootstrap alert 元件（`<div class="alert">`），在 footer 上方顯示。
- 後端正常：`alert-success`
- 後端無法連線：`alert-danger`
- 需有關閉按鈕（`alert-dismissible`）或自動消失

## 需求二：Footer 置底佈局

Footer 行為：
- 內容未滿整頁高 → Footer 固定在視窗最底部
- 內容超過整頁高 → Footer 緊接內容下方（隨頁面滾動）

標準做法：整個 app 外層用 flexbox column + `min-height: 100vh`，main content 區域 `flex: 1`，footer 自然被推至底部。

## 影響範圍
- `src/components/Footer.vue`（alert 邏輯 + 移除 sticky CSS）
- 各頁面根元件需包裝 flex column 結構：
  - `src/pages/home/Home.vue`
  - `src/pages/login/Login.vue`
  - `src/admin/App.vue`
- `src/assets/scss/main.scss`（全域 body/html flex 設定）
