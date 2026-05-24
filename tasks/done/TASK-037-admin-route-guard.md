# TASK-037: Admin 路由守衛

**狀態**：完成
**需求**：REQ-014
**Assignee**：Frontend-Agent
**Dependencies**：TASK-034

## 說明
Admin SPA 目前無身份驗證守衛，未登入使用者可直接存取所有頁面。
在 router 加入全域 `beforeEach` 守衛，無 token 時強制導回登入頁。

## 步驟
- [x] 在 `src/admin/router/index.ts` 加入 `beforeEach` 守衛
- [x] 確認 `/logout` 路由已在條件中排除，不被守衛攔截

## Result
- **結論**：路由守衛實作完成，未登入時一律導回 `/login.html`，`/logout` 路由不受影響。
- **時間**：2026-05-24
