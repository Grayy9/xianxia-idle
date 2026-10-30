# 仙途放置 MMO Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 交付可在本机浏览器运行、支持挂机成长和两人共享市场的仙侠放置游戏。

**Architecture:** Go 标准库 HTTP 服务掌管角色、行动结算和交易；单一互斥锁保护持久化状态。原生网页请求 JSON API 并轮询状态。

**Tech Stack:** Go 1.25、HTML、CSS、JavaScript、JSON 文件。

**Spec:** `docs/superpowers/specs/2026-10-29-xianxia-idle-design.md`

## Global Constraints

- 仅监听 `127.0.0.1`，不添加运行时第三方依赖。
- 一人同时只有一个挂机项目，行动周期 5 秒，离线补算上限 8 小时。
- 服务端独占计算资源与交易，状态提交后才返回成功。

## Review Focus

- 非法 Cookie 必须返回未登录状态，不能访问其他角色。
- 非法数量、价格或不存在的挂单必须拒绝且状态不变。
- 挂机切换前必须结算旧项目，重启后不能重复结算同一时间。
- 两个买家竞争同一挂单时不能超卖。
- 输入显示必须防止昵称或市场字段注入 HTML。

### Task 1: 游戏规则与存储

**Files:** `go.mod`, `internal/game/game.go`, `internal/game/game_test.go`

**Interfaces:** `Store` 持有 `State`，暴露 `CreatePlayer`, `Snapshot`, `SetActivity`, `CraftPill`, `UsePill`, `ListItem`, `Buy`, `Cancel`。

- [x] 先写规则测试：挂机 5 秒与 8 小时上限、切换、炼丹、服用、等级、两人交易、部分购买与取消、非法操作状态不变。
- [x] 运行 `go test ./internal/game` 观察预期失败。
- [x] 实现最小规则、时钟注入和 JSON 快照持久化。
- [x] 运行 `go test ./internal/game` 确认通过。

### Task 2: HTTP API 与身份

**Files:** `internal/server/server.go`, `internal/server/server_test.go`, `cmd/xianxia-idle/main.go`

**Interfaces:** `/api/session`, `/api/create`, `/api/activity`, `/api/craft`, `/api/use`, `/api/listings`, `/api/buy`, `/api/cancel`。

- [x] 先写 HTTP 测试：两套 Cookie 独立、未经授权拒绝、请求验证、重启状态恢复。
- [x] 运行 `go test ./internal/server` 观察预期失败。
- [x] 实现服务器与静态资源路由。
- [x] 运行 `go test ./internal/server` 确认通过。

### Task 3: 浏览器游戏界面

**Files:** `web/index.html`, `web/style.css`, `web/app.js`, `README.md`

- [x] 实现首次创建角色、状态面板、三种挂机、炼丹服用、市场挂单/购买/取消和自动刷新。
- [x] 用浏览器完成采药、炼丹服用；再用独立 HTTP 会话创建第二名角色，并在浏览器完成购买。
- [x] 检查手机窄屏、键盘焦点、表单错误和状态提示。
- [x] 运行 `go test ./...` 与 `go vet ./...`，记录结果。
