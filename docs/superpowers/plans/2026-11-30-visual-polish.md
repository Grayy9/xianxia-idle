# 山海行 UI 与模型优化 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans inline. 用户授权直接推进；原地保留混合工作区，不自动提交。

**Goal:** 让五境战斗、角色与敌人更容易辨认，提升国风场景和手机操作品质。
**Architecture:** 复用服务端快照，Canvas按不同造型/姿态绘制，稳定DOM更新进度和首领信息。客户端只负责表现。
**Tech Stack:** Go1.25 / 原生JS / Canvas / CSS，无依赖增加。
**Spec:** `docs/superpowers/specs/2026-11-30-visual-polish-design.md`

## Global Constraints
伤害、碰撞、协议与奖励不改；首领预警世界范围前260/后24/高55，不受1.65倍体型影响。手机320/390px无溢出、操作至少48px。暂停与reduced-motion停止装饰时间动画。保留存档与历史exe。

## Review Focus
1. 同一房间改变快照不会替换输入节点或丢焦点。
2. 普攻处于功法冷却中不误用功法姿态。
3. 暂停/菜单时帧循环不继续人物装饰动画。
4. 手机首领HUD与选择面板不互相挡住操作。
5. 大型首领外观不能放大地面预警范围。

### Task 1: 横扫保护
- [x] Go测试覆盖完整无无敌26步、周期1/2JSON跑至第三击、前200px横扫中恢复。
- [x] Canvas测试记录实际路径和变换，验证两朝向世界范围；对移除JSON字段/放大预警进行内存变异验证测试会失败。
- [x] `go test ./internal/action -count=1` 和 action Web通过。

### Task 2: HUD 与模型
Files: `web/action-game.{js,css,test.cjs}`。
Consumes: `run.room/player/enemies`权威快照。
Produces: `enemyForm(enemy)`造型分类、`playerPose(player,moving)`姿态、稳定HUD及Canvas绘图。
- [x] 先写行为测试：敌人轮廓分类、普通/功法挥击区分、首领血条跟随生命/死亡、五境aria-current、冷却/缺灵力。
- [x] 观察失败，再实现HUD/模型/场景与CSS；视觉细节以真实截图验收。
- [x] 定向Web与语法检查通过。

### Task 3: 验收与交付
- [x] 独立Chrome测试首领/五境、窄屏/横屏/低动态，查看截图。
- [x] 全量Go测试/vet/build、全部Web、两份JS语法、diff。
- [x] 按requesting-code-review派一次只读审查；处理实质问题。
- [x] 46横扫与47视觉记录、README/索引/计划同步。
- [x] 核对8093的临时存档命令后安全重启预览，HTTP200；关闭QA进程。
