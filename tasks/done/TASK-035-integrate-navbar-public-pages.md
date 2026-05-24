# TASK-035: 修正 Home 入口點並整合 Navbar 至公開頁

**狀態**：完成
**需求**：REQ-014
**Assignee**：Frontend-Agent
**Dependencies**：TASK-033

## 說明
目前 `src/main.ts` mount 的是空白 placeholder `App.vue` 而非 `Home.vue`，需修正。
同時將共用 Navbar 整合至 Home 與 Login 頁面。

## 步驟
- [x] 更新 `src/main.ts`：mount 目標改為 `Home.vue`
- [x] 更新 `src/pages/home/Home.vue`：引入 Navbar（public 模式）
- [x] 更新 `src/pages/login/Login.vue`：引入 Navbar（public 模式）
- [x] 清空 `src/App.vue` 並標記為未使用

## Result
- **結論**：Home 入口點修正完成，Home 與 Login 頁面皆已整合 Navbar（public 模式）。
- **時間**：2026-05-24
