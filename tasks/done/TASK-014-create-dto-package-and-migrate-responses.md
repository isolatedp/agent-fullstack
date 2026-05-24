# 任務：TASK-014-建立 DTO 套件並遷移回應結構

**狀態**：已完成
**需求**：REQ-007
**執行者**：Backend-Agent
**依賴**：無

**說明**：建立新的 `dto` 套件，並將所有回應 DTO 從 `models` 移至 `dto`，以分離 ORM 實體與資料傳輸物件。

## 步驟：
- [x] 建立目錄 `projects/agent-fullstack/agent-fullstack-backend/code/dto/`。
- [x] 建立 `projects/agent-fullstack/agent-fullstack-backend/code/dto/response.go`。
- [x] 將 `InternalResponse`、`ApiResponse`、`NewInternalResponse`、`ToApiResponse` 從 `models/rbac_models.go` 移至 `dto/response.go`。
- [x] 更新專案中所有 `models.InternalResponse` 與 `models.ApiResponse` 的引用為 `dto.InternalResponse` 與 `dto.ApiResponse`。
- [x] 確認 `models/rbac_models.go` 僅包含 ORM 實體。

## 結果：
成功建立 `dto` 套件，並將所有回應 DTO 從 `models/rbac_models.go` 遷移至 `dto/response.go`。已更新 controllers、logics、repositories 及 middleware 中的所有引用。`models` 套件現在專門存放 ORM 實體。
