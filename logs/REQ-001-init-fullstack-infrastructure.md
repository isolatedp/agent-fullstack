# 需求：REQ-001-初始化全端基礎設施

**狀態**：已完成
**說明**：建立名為 `agent-fullstack` 的全端框架基礎設施。

## 技術規格：
- **架構**：Monorepo，`code/`（原始碼）與 `docker/`（環境設定）分離。
- **前端**：Vue 3（Composition API）、Pinia、Vue Router、多入口（MPA）處理一般頁面，SPA（Vue Router）處理後台。
- **前端伺服器**：使用 Node.js 伺服器提供建置產物。
- **後端**：Go + Gin + GORM + SQLite。
- **Nginx**：全域 Nginx 作為反向代理；各組件的 `docker/` 目錄下設有本地 Nginx 供單獨驗證。
- **目錄結構**：
  - `agent-fullstack-frontend/{.env, code/, docker/{Dockerfile, docker-compose.local.yml, nginx/}}`
  - `agent-fullstack-backend/{.env, code/, docker/{Dockerfile, docker-compose.local.yml, nginx/, storage/}}`
  - `agent-fullstack-nginx/docker/{nginx.conf, Dockerfile}`
  - 根目錄 `docker-compose.yaml` 用於全域整合。
- **資料持久化**：所有組件必須持久化；SQLite 存放於 `backend/docker/storage/`。
