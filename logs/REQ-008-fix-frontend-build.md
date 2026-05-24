# 需求：REQ-008-修復前端建置失敗

**狀態**：已完成
**來源**：使用者 CLI 請求
**日期**：2026-05-23

## 說明
前端建置流程目前在 Docker 容器中執行 `npm run build` 步驟時失敗。

### 觀察到的錯誤
`vue-tsc` 崩潰，錯誤訊息如下：
`Search string not found: "/supportedTSExtensions = .*(?=;)/"`

### 目標
確保 `docker compose build` 能成功完成 `agent-fullstack-frontend` 服務的建置。需解決導致 `vue-tsc` 崩潰的版本不相容或設定問題。

## 驗收標準
- [ ] `npm run build` 在前端環境中執行時無錯誤。
- [ ] `docker compose build` 成功建置前端映像檔。
- [ ] 應用程式可透過現有的 Docker Compose 設定正常部署。
