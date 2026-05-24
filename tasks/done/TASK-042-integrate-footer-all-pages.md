# TASK-042: 整合 Footer 至所有頁面

**狀態**：完成
**需求**：REQ-016
**Assignee**：Frontend-Agent
**Dependencies**：TASK-041

## 說明
將共用 Footer 元件整合至三個頁面入口。

## 步驟
- [x] `src/pages/home/Home.vue`：引入並加入 `<Footer />`
- [x] `src/pages/login/Login.vue`：引入並加入 `<Footer />`
- [x] `src/admin/App.vue`：引入並加入 `<Footer />`

## Result
- **結論**：Footer 已整合至三個頁面，HMR 自動更新，無需重啟容器。
- **時間**：2026-05-24
