# 宗门委托 Implementation Plan

> **For agentic workers:** Use test-driven-development and execute this plan inline. Preserve the existing mixed worktree; do not commit unrelated changes.

**Goal:** 增加三个无期限、自选路线、八小时补槽的宗门委托及声望称号。
**Architecture:** content生成56模板；realm维护槽标识、普通胜场基线与补充时钟；Store沿用锁与存盘事务；world提供权威进度；前端稳定槽卡及筛选对话框。
**Tech Stack:** Go、原生JavaScript/CSS、JSON。
**Spec:** ../specs/2026-11-28-sect-commissions-design.md

## Global Constraints

- 三槽，每八小时只补一个，最多三槽；模板不重复，操作不改变行动。
- 交付24原料/6成品，讨伐接取后10普通胜利；无期限。
- 修为2/5/10/20/40/80/160乘路线1/2/3；声望档序号乘路线，无灵石产出。
- 旧档字段nil兼容；过期标识不能影响后继；溢出原子拒绝。

## Review Focus

离线补槽边界和满槽停表；接取前/首领/失败胜场排除；同模板重叠与旧请求重放；并发或存盘失败原子性；轮询或弹窗时的禁用与焦点保持。

## Task 1: 目录、生命周期与经济边界

- [x] 添加content/realm失败测试：56关联模板、奖励上限、三槽、交付、防重、基线、补槽、溢出；运行观察失败。
- [x] 新增content/commissions.go、realm/commissions.go；接入State/Cmd/New/Advance/Command和普通战胜利结算。
- [x] 定向Go测试通过，包括30天最大发奖模型。

## Task 2: 存档与API

- [x] 添加真实Store及HTTP失败测试：离线交付、重启、并发、会话隔离。
- [x] WorldView提供权威委托状态；运行并通过定向测试。

## Task 3: 页面

- [x] 页面失败测试：接取、交付、放弃、权威资格、筛选草稿、节点保持、finally禁用、来源导航。
- [x] 新增委托页面/选择对话框，接入导航/轮询/命令；复用既有物品与配方入口，增加窄屏样式。
- [x] 页面测试通过，Chrome隔离存档验证真实交付、重启/刷新、防重及1440/390/320布局并保存截图。

## Task 4: 审查与交付

- [x] 独立代码审查，必要修复先红后绿。
- [x] go test ./... -count=1、go vet ./...、go build ./...、node --check web/play.js、node --test web/*.test.cjs、git diff --check。
- [x] 新增40号实装记录，更新README及设计索引，记录测试与边界。
