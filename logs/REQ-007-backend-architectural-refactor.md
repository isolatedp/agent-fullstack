# REQ-007：後端架構重構

**狀態**：已完成
**日期**：2026-05-23

## 目標
重構後端架構，將 DTO 與 Model 解耦，並引入正式的請求驗證層，以提升可維護性與關注點分離。

## 核心變更

### 1. DTO 分離
- 建立新的 `dto` 套件。
- 將所有回應相關結構（`InternalResponse`、`ApiResponse`）從 `models` 移至 `dto`。
- 建立 Request DTO 模式，封裝進入的請求參數。
- 確保 `models` 套件僅包含 ORM 實體。

### 2. 請求驗證層
- 實作一個驗證機制，在請求抵達 `Controller` 前進行攔截。
- 流程必須為：`Router` → `請求驗證（DTO）` → `Controller` → `Logic`。
- 驗證應在 `Controller` 邏輯執行之前完成。

### 3. Logic 與 Service 邊界釐清
- 明確劃分職責：
  - `Logic`：業務流程編排（呼叫 Services 或 Repositories）。
  - `Service`：通用、可重用的工具邏輯。
  - `Repository`：純粹的資料存取，使用 `Models`。

## 完成標準
- `models` 套件中不存在任何回應／請求 DTO。
- Controller 不再執行手動參數驗證；接收的是已驗證的 DTO。
- 程式碼編譯時無循環引用。
