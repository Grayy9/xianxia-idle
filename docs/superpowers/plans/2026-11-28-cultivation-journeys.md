# 修行历程 Implementation Plan

> **For agentic workers:** Use executing-plans in this session; preserve the existing working copy and its uncommitted changes.

**Goal:** 交付21项可追踪、可跳转、奖励只领取一次的长期历程挑战。

**Architecture:** content.Data 附加历程目录；realm 根据现有完成记录计算资格并提交领取；WorldView 输出服务端进度；原生Web只展示目录、快照与发起命令。

**Tech Stack:** Go 1.25、原生 JavaScript/CSS、Go 与 node:test。

**Spec:** `docs/superpowers/specs/2026-11-28-cultivation-journeys-design.md`

## Global Constraints
- 在用户指定的现有工作区继续，保留所有未提交改动，不重置、清理或自动提交混合工作区。
- 一项一次性奖励；不改变产量、战斗、离线8小时和单行动规则。
- 三条独立路线、七档，目标与奖励使用设计表；目录和资格由服务端提供。

## Review Focus
- 只计算同档成功采集/制作，库存和其他档不冒充进度。
- 旧档空标记、JSON往返、服务重启后不重复发奖。
- 并发请求只成功一次，失败请求不修改资源。
- 请求结束后不能错误启用未达成/已领取按钮。
- 相关行动跳转保留区域，不自动启动行动；移动端无横向溢出。

### Task 1: 目录、资格与领取
- [x] 编写目录与realm失败回归；运行并观察失败。
- [x] 新建 content/journeys.go 与 realm/journeys.go，接入目录和领取命令。
- [x] 覆盖21项、同档累计、失败/未知/重复、旧档兼容及溢出，运行相关测试。

### Task 2: 持久化与服务端快照
- [x] 编写真实Store领取、重启及并发回归，观察失败。
- [x] WorldView 增加 journeys 权威进度；验证离线成果、已领取标记和并发事务。

### Task 3: 页面与交互
- [x] 用真实renderer/click handler编写导航、进度、领取命令、跳转和请求恢复失败回归。
- [x] 增加历程页、轮询状态、导航和自适应样式。
- [x] 运行定向测试、浏览器检查，修正发现的问题。

### Task 4: 完整验证与记录
- [x] 更新README、设计索引及39号实装记录。
- [x] 运行 go test、vet、build、全部Web测试、JS语法与diff检查。
- [x] 独立复核新增功能，处理有依据的问题并记录剩余限制。
