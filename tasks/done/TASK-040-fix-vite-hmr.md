# TASK-040: 修正 Vite HMR 在 Docker 環境無效

**狀態**：完成
**需求**：REQ-015
**Assignee**：Frontend-Agent
**Dependencies**：無

## 說明
開發環境下修改 `.vue` 檔案後瀏覽器無即時更新，原因有二：
1. `hmr.clientPort` 未設定，HMR WebSocket 嘗試連 Vite port 3000，但瀏覽器從 Nginx port 80 進入
2. Windows host 掛載 Docker volume 時不觸發 inotify，Vite 檔案監聽需改用 polling

## 步驟
- [x] `vite.config.ts` 加入 `watch: { usePolling: true }`
- [x] `vite.config.ts` 加入 `hmr: { clientPort: 80 }`
- [x] 重啟前端容器套用設定，確認 Vite 正常啟動

## Result
- **結論**：HMR WebSocket 正確透過 Nginx port 80 建立連線，polling 模式確保 Windows volume 檔案變更能被偵測。
- **時間**：2026-05-24
