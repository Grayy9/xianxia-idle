# 模型与境内指引 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** 提高七阶首领和奇遇模型辨识度，提供准确境内方位与出招状态。
**Architecture:** 纯前端读取现有run；小型派生函数用于HUD和测试；Canvas绘制置于现有世界变换中，不修改Go。
**Tech Stack:** Go / 原生JS / Canvas / CSS / Node test / Chrome CDP。
**Spec:** docs/superpowers/specs/2026-12-01-model-readability-design.md

## Global Constraints
在现有工作区保留全部历史修改，不自动提交；不改战斗、经济、输入与存档；不读正式存档QA。模型不能扩大世界预警。按钮≥48px，保留低动态与暂停。

## Review Focus
- 旧首领快照缺失周期：保守说明，不能把缺省当可靠横扫预告。
- 死亡/已取用/终态：隐藏失效标记，目标不能仍写战斗。
- 行迹节点：轮询和不同目标不替换节点或Canvas/按钮。
- 首领/奇遇造型：预警独立于1.65模型缩放，不暗示新增招式。
- 窄屏和低动态：长文字自然换行，无装饰时间动画。

### Task 1: 境内行迹与首领状态
**Files:** web/action-game.js, web/action-game.css, web/action-game.test.cjs
**Interfaces:** 新增trailState(run)与bossIntent(enemy)，实际HUD消费。
- [ ] 写回归：各阶段目标、超界位置、死亡/已用标记、缺失周期、普通/横扫/恢复，以及稳定节点。
- [ ] 执行定向测试确认RED。
- [ ] 仅实现派生函数、稳定HUD节点与局部样式。
- [ ] 动作页测试GREEN。

### Task 2: 七首领与奇遇模型
**Files:** web/action-game.js, web/action-game.test.cjs
**Interfaces:** drawBoss(e,t,reduce)在drawEnemy已有模型变换中调用；每个boss id对应形态，未知id保留山魈后备。
- [ ] 增加实际Canvas路径回归，确认不同首领不再共用全部路径；已用藏匣改变轮廓。
- [ ] 测试RED后绘制七形态和三个奇遇，保持权威危险区与暂停。
- [ ] 用现有真实快照构造隔离渲染画廊，检查七形态和三奇遇；回归GREEN。

### Task 3: 验证与交付
**Files:** docs/design/48-model-readability.md, README.md, docs/design/README.md, docs/ui/*, 本计划与.planning记录
- [ ] Go全量test/vet/build、两JS语法、Web全量、git diff --check。
- [ ] 独立只读审查本轮局部差异；必要修复先RED后GREEN。
- [ ] Chrome 1440/390/320/844，真实五境、键盘/触控、暂停/低动态、无JS异常，查看截图。
- [ ] 更新文档和计划；保留独立存档启动预览并确认HTTP200。

Pre-flight: Task 2只共享Task 1的现有HUD容器，无新数据协议；Canvas world危险范围由既有测试独立保护。
