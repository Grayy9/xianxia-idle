# 问道试炼 Implementation Plan

> **For agentic workers:** Execute inline with test-driven-development. Preserve the user's existing mixed worktree.

**Goal:** 实装七档三阵单人试炼、成绩记录与一次性首通奖。
**Architecture:** content.Trials独立目录，不改变601行动。realm.Current.Trial携带挑战元数据，复用原怪物ActionID和战斗时钟，但独立处理结局与奖励。WorldView提供权威资格，前端增加稳定卡片页及试炼行动条。
**Tech Stack:** Go、原生JavaScript/CSS、JSON。
**Spec:** ../specs/2026-11-28-wayfarer-trials-design.md

## Global Constraints

- 七档三阵，当前行动和队列均空才能开始，以现有HP/MP入场，无等级门槛。
- 阵间不自然恢复；补给按每阵正常消耗；战败180秒恢复后结束，不自动重复。
- 不发普通战奖励、不增加普通计数/解锁；七项首通合计1585灵石、4045修为。
- 旧档nil兼容；失败请求不得提交奖励；八小时离线与序列化继续成立。

## Review Focus

试炼阶段被普通start/enqueue拆开；备战自然回复破坏消耗策略；失败/撤退重复记录；跨阵丢失血蓝与补给状态；刷新/并发重复发奖、离线报告和页面资格误读。

## Task 1: 目录与试炼生命周期

- [x] content/realm测试先观察缺少目录与未知trial_start的失败。
- [x] 实现content/trials.go及realm/trials.go，接入Current/State/Cmd、combatStep、Advance、stop/start锁定。
- [x] 验证三阵、战败恢复、撤退、主动退出、补给、无阵间回复、成绩与隔离、存档/离线等价。

## Task 2: 权威视图、奖励与事务

- [x] Store/HTTP失败回归：状态、离线通关、领取、重启、防重并发、保存失败与会话隔离。
- [x] 接入WorldView与OfflineSummary的试炼状态/通关信息；实现trial_claim及上限检查。
- [x] 定向Go验证通过。

## Task 3: 页面与浏览器

- [x] 页面失败回归：导航、开战资格、阵容详情、当前阵、领取资格、轮询节点、finally、焦点。
- [x] 实现问道试炼页、全局试炼行动条、离线摘要与移动样式。
- [x] Web定向通过；Chrome隔离存档真实开战/通关/领奖/防重/重载、窄屏与焦点验证并截图。

## Task 4: 交付

- [x] 独立只读审查并处理问题。
- [x] Go全量test/vet/build、Web全量、JS语法、diff空白检查。
- [x] 41号实装记录、README、设计索引和计划状态全部同步。
