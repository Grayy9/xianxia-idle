# 境中奇遇 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement inline. 用户已授权直接推进，当前混合工作区原处执行，不提交历史修改。

**Goal:** 五境途中增加商店、泉水、藏匣和六法器构筑。
**Architecture:** `internal/action/encounters.go`管生成与原子选择，action.go接入真实战斗效果，realm+Store负责事务，Canvas共享原输入和请求锁。
**Tech Stack:** Go1.25 / Canvas / 原生JS / JSON，无新依赖。
**Spec:** `docs/superpowers/specs/2026-11-30-encounters-design.md`

## Global Constraints

不改变局外经济或旧挂机；保留混合工作区、正式存档、旧exe。新字段omitempty，旧动作存档可恢复。

## Review Focus

奇遇阶段不能提前settled或解除养成锁；同帧伤害先于交互；雷鸣每敌每冲刺一次；刷新不能重复买/取/召唤；失焦与选择在途不自动恢复。

### Task 1: 核心

Files: `internal/action/encounters{,_test}.go`, `action.go`。
接口：`Active(*Run) bool`, `ResolveEncounter(*Run,id,option string) error`。新增序列化字段并在Step中接入地标、击杀奖、法器效果。
- [x] RED→GREEN：真实接近交互、敌人伤害优先、三个事件一次处理、六法器真实伤害/冷却/恢复、跨房/重启。

### Task 2: 生命周期

Files: `internal/realm/{expedition,realm}.go`，realm/game/server测试。
接口：`Cmd.EncounterID/OptionID`，`expedition_encounter`。
- [x] RED→GREEN：奇遇冻结和锁定、非法/重复选项、存档重启、并发只一次、写失败回滚、会话隔离。

### Task 3: 界面

Files: `web/action-game.{js,css,test.cjs}`、play.js阶段识别。
- [x] RED→GREEN：interact只按一次、奇遇冻结、面板报价与禁用、共享请求和节点保持。真实Chrome键盘E、触控、一次交易/恢复/守卫战、窄屏与完整五境。

### Task 4: 验证交付

- [x] 独立只读审查和必要修复；Go test/vet/build、全部Web、JS语法、diff检查。
- [x] 文档45、README、索引、计划完成，隔离服务停止。

完成证据见`docs/design/45-room-encounters.md`。Web128项、Go全量通过；独立复核关闭“遇”的键盘Minor，Chrome全新角色完成三类奇遇及五境。保留混合工作区，无提交或exe覆盖。
