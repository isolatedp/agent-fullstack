# TASK-044: 全站 Footer 置底佈局

**狀態**：完成
**需求**：REQ-017
**Assignee**：Frontend-Agent
**Dependencies**：無

## 說明
使用 flexbox column 佈局：`html, body` 設 `height: 100%`，每個頁面根元件用 `min-height: 100vh; display: flex; flex-direction: column`，中間內容區塊 `flex: 1`，Footer 自然被推至底部。

## 步驟
- [x] `src/assets/scss/main.scss` 加入 `html, body { height: 100%; }`
- [x] `src/pages/home/Home.vue`：外層 `d-flex flex-column min-vh-100`，內容區 `flex-grow-1`
- [x] `src/pages/login/Login.vue`：同上，main 區同時保留 `d-flex align-items-center` 使表單垂直置中
- [x] `src/admin/App.vue`：同上結構調整
- [x] `src/components/Footer.vue`：移除 `position: sticky` scoped CSS

## Result
- **結論**：全站 flex column 置底佈局完成。內容不足一頁時 Footer 貼底，超過一頁時隨內容自然延伸。
- **時間**：2026-05-24
