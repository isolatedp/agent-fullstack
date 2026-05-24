# 任務：TASK-018-釐清 Logic 與 Service 邊界

**狀態**：已完成
**需求**：REQ-007
**執行者**：Backend-Agent
**依賴**：TASK-017

**說明**：釐清並強制執行 Logic、Service 與 Repository 層之間的邊界。

## 步驟：
- [x] 審查 `logics/*.go`，確保其僅負責流程編排（呼叫 Services 或 Repositories）。
- [x] 將 `logics/` 中通用、可重用的邏輯移至 `services/`。
- [x] 確保 Repositories 僅與 `models/` 互動，並回傳 `dto.InternalResponse` 或實體。

## 結果：
成功釐清各層邊界。建立 `TokenService` 封裝 token 雜湊邏輯，將底層密碼學呼叫從 `AuthLogic` 中移出。審查所有 Logic 與 Repository 檔案，確認符合「編排 vs 實作」的職責劃分。
