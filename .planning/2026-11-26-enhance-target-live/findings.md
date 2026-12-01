# 发现

- `renderAction()` 在页面首次渲染时生成 `#target`，`updateLive()` 原本没有刷新该 select；角色轮询后的新装备无法成为祭炼目标，已消失装备仍可能留在草稿中。
- `syncMarketChoices()` 已有保留 select 节点和选择值的模式，但“目标装备已无效”需要独立状态文本，避免把装备 ID 当成物品名。
- 现有前端测试使用真实 `play.js` renderer 与轻量 DOM，可在 `page-interactions.test.cjs` 增加回归。
- UI 指引建议将失效原因放在控件附近并保留编辑状态；本轮通过 `aria-describedby="target-state"` 与状态文本实现。
