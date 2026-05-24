# TASK-034: 修正 Admin SPA 根架構

**狀態**：完成
**需求**：REQ-014
**Assignee**：Frontend-Agent
**Dependencies**：TASK-033

## 說明
目前 `admin/main.ts` 直接 mount `Dashboard.vue`，router 與 Pinia 完全未掛載。
需建立 `src/admin/App.vue` 作為根元件（含 Navbar + router-view），並重新接好整個 Admin SPA。

## 步驟
- [x] 新增 `src/admin/App.vue`：引入 Navbar（admin 模式）+ `<router-view />`
- [x] 更新 `src/admin/main.ts`：引入 Pinia、router、Admin App.vue，依序 `.use(createPinia()).use(router).mount('#app')`
- [x] 確認 `admin.html` 入口指向 `/src/admin/main.ts`（已正確，無���修改）

## Result
- **結論**：`src/admin/App.vue` 建立完成，`admin/main.ts` 重構完畢，Admin SPA 現在正確掛載 Pinia + router。
- **時間**：2026-05-24
