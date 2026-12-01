# 普通敌人造型与窄屏姓名实现计划

> **For agentic workers:** 按任务逐步执行并先写回归测试。所有计划步骤在当前混合工作区中原地完成；不要重置、清理或提交整份工作区。

**Goal:** 为图鉴普通敌人提供与物种相符的Canvas轮廓，并在小屏完整显示较长角色名。

**Architecture:** 在 `web/action-game.js` 根据已有敌人名称分类并绘制几何剪影；远近程属性继续由现有状态提示渲染。仅调整 `web/action-game.css` 的姓名折行和首领面板间距，不触碰Go战斗逻辑。

**Tech Stack:** Go服务端已有快照、原生JavaScript、Canvas 2D、CSS、Node测试与隔离Chrome/CDP验收。

**Spec:** `docs/superpowers/specs/2026-12-01-enemy-models-design.md`

## Global Constraints

- 不变更战斗数值、输入协议、碰撞范围、存档或服务端逻辑。
- 远程属性与蓄力提示保留，不因模型分类而改变。
- 手绘造型须在偏好减少动态时保持稳定。
- 移动端操作按钮维持至少48px且不产生横向溢出。

## Review Focus

- 具有多个词缀的图鉴名称按稳定优先级匹配正确物种。
- 所有28种普通敌人均被分类，Boss仍命中专用剪影。
- 模型的绘制几何彼此可辨，且不改变预警世界坐标。
- 远程模型依然显示远程标签与蓄力环。
- 长角色名折行后首领HUD不与生命/灵力面板重叠。

---

### Task 1：先用图鉴清单锁定物种分类和轮廓差异

**Files:** Test `web/action-game.test.cjs`；源数据 `internal/content/catalog.json`。

- [x] 断言28种普通图鉴怪物逐项落到预期物种类别，并确认Boss优先级与远程未知名回退。
- [x] 在实际Canvas挂载测试中断言新增物种几何不同于旧通用兽形与彼此。
- [x] 运行 `node --test web/action-game.test.cjs`，确认测试因尚未支持类别而按预期失败。

### Task 2：按物种绘制新剪影并通过定向测试

**Files:** Modify `web/action-game.js`。

- [x] 实现图鉴名称分类：蜂萤群、龟蟹、兔貂、蝎蛛蛾、狐狼、野猪、蛇、鸟、藤木、甲卫/守卫/石傀/魔将、灵体、鲛、水母。
- [x] 为新类别绘制简洁独立Canvas轮廓；未知敌人保留现有回退。
- [x] 运行定向测试并确认全部28项分类、几何差异及既有横扫坐标测试通过。

### Task 3：窄屏姓名折行并实测视图

**Files:** Modify `web/action-game.css`；QA script `.test-tmp/browser-visuals.cjs`；截图 `docs/ui/xiantu-visual-model-gallery.jpg` 与移动画面。

- [x] 先在浏览器QA脚本加入长名折行、状态字段可见、首领面板不重叠断言，并观察旧样式失败。
- [x] 允许HUD姓名折行；仅在窄屏调整版面与首领面板起始位置。
- [x] 生成全部普通敌人的画廊，在Chrome中查看1440、390、320和横屏尺寸；检查远程标签/蓄力、48px按钮、无横溢与JS异常。

### Task 4：综合验证和记录

- [x] 运行所有Web测试、Go全量测试、vet、build、两份JS语法检查和 `git diff --check`。
- [x] 新增 `docs/design/49-enemy-models.md` 并更新README与设计索引。
- [x] 保留隔离存档和既有工作区改动，停止隔离QA进程。
