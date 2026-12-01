# 首领横扫 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans inline. 用户已有“直接推进”授权，在当前混合工作区保留并增量修改；不提交整份工作区。

**Goal:** 为动作首领提供每三次攻击一次的可读横扫，扩大跳跃与冲刺的战术用途。
**Architecture:** Enemy保存攻击周期和当前招式；Step发起/结算，Canvas在世界坐标绘制对应范围，HUD显示剩余蓄力和应对方法。
**Tech Stack:** Go1.25 / Canvas / 原生JS / JSON，无新依赖。
**Spec:** `docs/superpowers/specs/2026-11-30-boss-sweep-design.md`

## Global Constraints

仅动作首领，26步蓄力、260px向前、身后24px容差、高度<55px；伤害、26步恢复、奖励沿用。新字段可选，旧普通蓄力保持，存档/暂停不推进。保留正式存档、旧exe和原混合工作区。

## Review Focus

预警长度不能被首领1.65倍体型缩放；倒计时必须使用26步；跳跃测试必须处于真实判定范围；JSON恢复继续到结算而非只比较字段；普通敌人与守匣灵影不能获得首领招式。

### Task 1: 权威判定

Files: `internal/action/action{,_test}.go`。
- [x] RED→GREEN：完整普通→普通→横扫→普通周期，26步前无伤害，前方200px命中、260px外/身后/55px高处无伤害，真实跳跃/冲刺命中范围内规避。
- [x] 新增`Enemy.BossAttacks int`和`BossSweep bool`可选JSON字段；周期保持0～2，第三次回0，避免计数无界。
- [x] 重载蓄力中JSON后逐步与未重载结果一致；暂停冻结，原首领蓄力无字段时结算普通攻击。

### Task 2: 预警体验

Files: `web/action-game.{js,test.cjs}`。
- [x] RED→GREEN：存活首领横扫才显示提示；26→13→0步倒计时与进度正确，死亡/过期招式不显示；实际mount后HUD随权威快照更新。
- [x] Canvas以世界坐标绘制260px前方和24px身后范围，55px高度，独立于1.65倍体型；提示跃起/冲刺。

### Task 3: 验证交付

- [x] Go test/vet/build，JS语法，全部Web，diff检查。
- [x] 独立首领fixture和Chrome验证普通两击后的横扫、键盘跳跃/冲刺、暂停/刷新/继续、桌面与窄屏；隔离QA关闭。
- [x] 一次独立只读审查，修复实际问题；46记录、README/索引、计划同步。
- [x] 只在确认独立预览使用临时存档后更新源码服务，保留其现有角色。
