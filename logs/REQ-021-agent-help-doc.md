# 需求單：[REQ-021] 建立協作指南文件 agent-help.md

**Type:** Doc

## 1. 需求描述 (Description)

使用者希望將「如何從空白專案逐步與指揮官協作、提出需求，最終建構出完整系統」的流程，整理為一份完善的參考文件，存放於 `projects/agent-fullstack/` 下，供日後開發者或新加入成員閱讀。

文件內容應涵蓋：
- Agent OS 協作模型說明（指揮官 / 執行者角色）
- 需求提出的四個波段（Foundation → Feature → DX → Polish）
- 每張需求單的撰寫格式與關鍵原則
- 常見錯誤與反面示例
- 以 agent-fullstack 的真實 REQ 歷史作為具體案例說明

## 2. 驗收條件 (Acceptance Criteria)

- [ ] `projects/agent-fullstack/agent-help.md` 檔案存在
- [ ] 文件包含協作模型、四波段、需求單格式、常見錯誤四個主要章節
- [ ] 文件引用至少 5 個來自本專案的真實 REQ 編號作為案例
- [ ] Markdown 格式正確，標題層級清晰

## 3. 參考資訊 (Context / References)

- `projects/agent-fullstack/project_memory.md`（REQ 歷史紀錄）
- `agent_manager.md`（系統規範，尤其是 CLI 攔截與需求單格式章節）
- 本次對話中關於四波段協作路徑的討論
