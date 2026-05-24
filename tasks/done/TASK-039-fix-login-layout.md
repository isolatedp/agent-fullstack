# TASK-039: 修正 Login 頁面跑版

**狀態**：完成
**需求**：REQ-015
**Assignee**：Frontend-Agent
**Dependencies**：TASK-038

## 說明
Navbar 加入後，`.login-page` 的 scoped `display: flex` 與 Bootstrap `.container`/`.row` 衝突，且 `min-height: 80vh` 未扣除 navbar 高度，導致表單偏移。

## 步驟
- [x] 移除 `.login-page` scoped CSS 中的 `display: flex` / `align-items` / `justify-content` / `min-height`
- [x] 外層改用 Bootstrap utility `d-flex align-items-center`，高度改為 `calc(100vh - 56px)`
- [x] 在 `.container` 外補一層 wrapper div 確保結構正確

## Result
- **結論**：Login 頁面表單垂直置中正常，Navbar 下方佈局無跑版。
- **時間**：2026-05-24
