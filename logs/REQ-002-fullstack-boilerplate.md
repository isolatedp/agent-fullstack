# REQ-002：全端骨架實作

## 1. 概覽
本需求定義 `agent-fullstack` 專案的基礎技術規格，確保架構具備健壯性、可擴展性與可追溯性。

## 2. 技術規格

### 2.1 前端
- **框架**：Vue 3（Composition API）
- **狀態管理**：Pinia
- **路由**：Vue Router
- **樣式**：Bootstrap 5（透過 NPM 安裝）
- **架構**：混合 MPA/SPA
  - MPA：`index.html`（首頁）、`login.html`（登入頁）
  - SPA：`admin.html`（後台儀表板）
- **認證**：透過 Axios 攔截器實作 JWT 認證。
- **標準狀態碼**：
  - `-9`：系統錯誤
  - `-5`：認證／授權錯誤
  - `0`：成功
  - `1`：警告／部分成功
  - `2`：驗證錯誤

### 2.2 後端
- **框架**：Go-Gin
- **架構**：深度分層架構
  - `core` → `router` → `controllers` → `logics` → `repositories` → `models` → `services`
- **授權**：基於角色的存取控制（RBAC）功能矩陣，採多對多關聯。
- **安全性**：基於資料庫的 JWT 管理，並搭配 IP 追蹤進行 Session 驗證。

### 2.3 資料庫
- **引擎**：SQLite
- **持久化**：資料存放於 `docker/storage/`，透過 Volume 掛載。
- **初始種子資料**：`super_admin` / `pwd1234@`

### 2.4 基礎設施（Nginx）
- **全域層**：全域反向代理，負責將請求路由至各組件。
- **本地層**：各組件（Frontend／Backend）具有獨立的 Nginx 設定，用於本地靜態資源處理與路由。

### 2.5 API 回應格式
所有 API 回應必須遵循以下標準結構：
```json
{
  "status": int,
  "message": "string",
  "data": interface{}
}
```
