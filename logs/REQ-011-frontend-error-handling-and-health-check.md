# REQ-011: 前端錯誤處理改善與健康狀態檢查

**來源**：CLI 直接需求（2026-05-24）

## 需求一：改善 Axios 錯誤訊息提取（Option A）

**問題**：`api/index.ts` 的 error handler 直接 `Promise.reject(error)`，未讀取後端回傳的 `error.response.data.message`。導致登入失敗時前端只顯示 Axios 預設的 "Request failed with status code 401"。

**修法**：在 interceptor 的 error handler 中提取後端 message：
```ts
(error) => {
  const msg = error.response?.data?.message;
  return Promise.reject(new Error(msg || error.message));
}
```

**影響範圍**：`agent-fullstack-frontend/code/src/api/index.ts`

---

## 需求二：前端新增後端健康狀態檢查

**問題**：前端目前沒有呼叫 `GET /api/v1/health` 的機制，無法得知後端是否正常運作。

**預期行為**：在適當時機（如 App 初始化或登入頁載入時）呼叫健康檢查 API，若後端不可用則顯示提示訊息。

**後端現有端點**：`GET /api/v1/health` → `{"status": 1, "message": "OK"}`

**影響範圍**：`agent-fullstack-frontend/code/src/api/index.ts`（或新增 health API 模組）、適當的 Vue 元件

---

## 技術背景
- Axios interceptor 位於 `src/api/index.ts`
- 後端 ApiResponse 格式：`{ status: number, message: string, data: any }`
- 健康檢查端點已存在於後端，無需後端修改
