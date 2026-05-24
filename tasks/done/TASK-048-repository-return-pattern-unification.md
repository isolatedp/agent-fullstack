# TASK-048: Repository 回傳模式統一

- **Assignee**: Backend-Agent
- **Dependencies**: 無
- **Source**: REQ-020 / B-2

## 目標
統一所有 repository 函式的回傳模式為模式 B，消除模式 A 與 C。

## 規範
- **有資料回傳**：`(entity, InternalResponse)` — entity 直接回傳，不塞進 Data
- **無資料（Create/Update/Delete）**：只回 `InternalResponse`

## 受影響檔案
- `agent-fullstack-backend/code/repositories/user_repository.go`
- `agent-fullstack-backend/code/repositories/token_repository.go`
- `agent-fullstack-backend/code/repositories/role_repository.go`（若存在）

## 步驟
- [x] 讀取所有 repository 檔案，逐一列出不符模式 B 的函式
- [x] 修正 `user_repository.go`：統一為模式 B
- [x] 修正 `token_repository.go`：統一為模式 B
- [x] 修正其他 repository 檔案（若有）：role_repository.go、permission_repository.go
- [x] 確認呼叫端（logics 層）對應更新，不因簽章改變而編譯失敗

## Result
完成（2026-05-24）。四個 repository 共 15 處 `NewInternalResponse` 中的 entity 參數改為 `nil`：
- Create/Update 函式：將成功回傳的 entity 改為 nil（函式簽章 `InternalResponse` 不變）
- GetByX 函式：將成功回傳的 entity 改為 nil（entity 已由第一個回傳值提供）
- Delete 函式原本已為 nil，無需修改
邏輯層不讀取 `.Data`（已驗證），簽章未變，無編譯問題。
