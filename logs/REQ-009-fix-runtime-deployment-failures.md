# REQ-009：修復 Runtime 部署失敗

**日期**：2026-05-24
**狀態**：已完成
**優先級**：高

## 問題描述
使用 `docker-compose up` 啟動系統時無法正常運行，具體問題如下：
- **後端容器**：以 `Exit Code 2` 或 `1` 退出。日誌顯示在資料庫種子初始化期間發生 `panic: runtime error: invalid memory address or nil pointer dereference`，原因是 `config.DB` 在 `seed.SeedDatabase()` 被呼叫之前尚未初始化。
- **Nginx 容器**：以 `Exit Code 1` 退出。日誌顯示 `[emerg] host not found in upstream "agent-fullstack-backend:8080"`，此為後端容器停止的連帶影響。

## 預期結果
- 後端容器應成功啟動並保持 `Up` 狀態。
- Nginx 容器應成功啟動並保持 `Up` 狀態。
- 透過 `docker ps` 完成全系統整合驗證。

## 驗收標準
- [x] 後端日誌顯示「Database connection established」與「Database seeding completed successfully」。
- [x] `docker ps` 顯示三個服務（frontend、backend、nginx）均為 `Up` 狀態。
- [x] Nginx 能成功代理請求至後端。
