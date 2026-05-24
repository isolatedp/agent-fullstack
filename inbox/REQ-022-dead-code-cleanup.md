# 需求單：[REQ-022] 清理累積死碼與修正邏輯缺陷

**Type:** Code

## 1. 需求描述 (Description)

經過死碼掃描，發現迭代開發過程中累積了未使用的程式碼、重複邏輯，以及兩處高影響的邏輯缺陷。本需求分批清理，並修正功能上可能有問題的部分。

---

## 2. 待確認項目清單

> ⚠️ 以下各項需與使用者逐一確認「要清 / 要留 / 要修」後，再補入正式驗收條件。

### 高影響（邏輯缺陷，可能影響功能）

- [ ] **H1**：`role_middleware.go` 比對的是 `RoleName`，應比對 `Permission`
  - 處理方向？`修正邏輯` / `暫時保留，日後統一重構`
  
- [ ] **H2**：`routes.go` 定義細粒度權限（`user_create` 等）但 `seed.go` 建粗粒度（`Users`），兩者不匹配
  - 處理方向？`統一為細粒度` / `統一為粗粒度` / `暫時保留`

### 中影響（未使用的 Repository 方法）

- [ ] **M1**：`role_repository.go` — `GetByID`, `Update`, `Delete`, `GetWithPermissions` 未被呼叫
  - 處理方向？`刪除` / `保留（未來 CRUD API 會用）`

- [ ] **M2**：`permission_repository.go` — `GetByID`, `Update`, `Delete` 未被呼叫
  - 處理方向？`刪除` / `保留（未來 CRUD API 會用）`

- [ ] **M3**：前端 `Dashboard.vue` — 三個無綁定按鈕 + 硬編碼統計數字
  - 處理方向？`移除按鈕` / `保留佔位，加 TODO 標注`

- [ ] **M4**：前端 `src/App.vue` — 已廢棄但未刪除
  - 處理方向？`刪除` / `確認是否還有其他用途`

### 低影響（殘留/重複程式碼）

- [ ] **L1**：`router.go` — `HealthCheck` 函式未使用
  - 處理方向？`刪除` / `整合至 routes.go`

- [ ] **L2**：`validator.go` — `ValidateParam` 未被呼叫
  - 處理方向？`刪除` / `保留（有規劃用途）`

- [ ] **L3**：`token_repository.go` — `DeleteByUserID` 未被呼叫
  - 處理方向？`刪除` / `保留（登出全裝置場景）`

- [ ] **L4**：`dto/user_request.go` — `UserIDRequest` 未透過 binding 使用
  - 處理方向？`刪除` / `改為正確使用`

- [ ] **L5**：前端登出邏輯在 `Navbar.vue` 與 `Logout.vue` 重複
  - 處理方向？`提取為 composable` / `保留現狀`

---

## 3. 驗收條件 (Acceptance Criteria)

> ⚠️ 待確認後補入。

## 4. 參考資訊 (Context / References)

- 死碼掃描來源：2026-05-24 對話紀錄
- `projects/agent-fullstack/project_memory.md`
