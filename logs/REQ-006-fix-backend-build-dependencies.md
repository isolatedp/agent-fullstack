# 需求：REQ-006-修復後端建置相依性

**狀態**：已完成
**說明**：修復後端 Go 專案在 Docker 建置時發生的依賴缺失與循環引用問題。

## 問題分析：
1. **依賴缺失**：`go.mod` 僅包含模組名稱，缺失所有第三方套件（Gin、GORM、JWT、Godotenv 等），導致 `go build` 失敗。
2. **循環引用（Import Cycle）**：編譯器報錯 `import cycle not allowed`，指出 `agent-fullstack-backend/core` 與 `agent-fullstack-backend/repositories` 之間存在循環依賴。

## 解決方案：
- **修復依賴**：重新生成／更新 `go.mod` 與 `go.sum`，確保所有 required modules 均被正確聲明。
- **解構循環引用**：分析 `core` 與 `repositories` 的依賴關係，將共用模型或介面提取至獨立層級或重新調整導入邏輯。
