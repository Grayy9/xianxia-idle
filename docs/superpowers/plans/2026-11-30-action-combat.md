# 横版动作战斗 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. 用户已授权直接推进，在当前混合工作区执行，不提交历史改动。

**Goal:** 可操作、可保存、真实碰撞判定的五房间横版肉鸽。
**Architecture:** 独立 `internal/action` 固定步长引擎；realm负责属性和结算；Store事务；原页面共享命令通道，Canvas局部更新。
**Tech Stack:** Go 1.25 / 原生 JS Canvas / JSON。
**Spec:** `docs/superpowers/specs/2026-11-30-action-combat-design.md`

## Global Constraints

保留旧资产、生产和回合历练；不读取正式存档验收，不覆盖旧exe，不提交混合工作区。不增加外部依赖。

## Review Focus

- 双标签旧输入与旧局请求不能重复结算。
- 时钟后退、断线、暂停与重启不能补跑无人战斗。
- 保存失败不能提交位置或奖励。
- 触控取消、失焦、输入框不能留下卡键。
- 旧档nil字段和资源上限必须兼容。

### Task 1: 动作核心

Files: `internal/action/{action.go,action_test.go}`。接口 `New(Config) *Run`、`Step(*Run,Input)`、`Choose(*Run,blessing,route)`。测试先失败，再实现移动/碰撞/无敌/预警/五房/祝福/JSON往返。运行 `go test ./internal/action -count=1`。

- [x] RED → GREEN 核心测试。

### Task 2: 事务接入

Files: `internal/realm/expedition.go`, `realm.go`, `internal/game/world.go`及测试、HTTP测试。命令 `expedition_start/input/pause/resume/choose/leave`。输入包含run_id/seq/steps/move/jump/attack/dash/skill。测试真实时钟限速、防重、离线冻结、普通进度隔离、重启、并发、写失败。运行 `go test ./internal/... -count=1`。

- [x] RED → GREEN 生命周期与事务测试。

### Task 3: Canvas 主体验

Files: `web/action-game.js`, `web/action-game.css`, `play.js`, `play.html`, `web/action-game.test.cjs`。使用原command返回权威world，稳定Canvas节点；键盘、触控和暂停。原camp页保持可达。Node验证输入/网络状态机，Chrome验证真实按键、触控、窄屏和截图。

- [x] RED → GREEN 输入状态机与UI；浏览器验收。

### Task 4: 交付

- [x] 独立只读审查并处理重要问题。
- [x] 全量Go测试/vet/build，Web测试，语法与diff检查。
- [x] 更新README、设计索引、实装说明与规划记录。
