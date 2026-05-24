# REQ-019: Toast 位置調整為右上角

**來源**：CLI 直接需求（2026-05-24）

## 需求說明
將 Footer Toast 的顯示位置從右下角改為可視畫面右上角。

## 影響範圍
- `src/components/Footer.vue`：Toast 容器 class 由 `bottom-0 end-0` 改為 `top-0 end-0`
