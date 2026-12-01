# Task Plan: 普通敌人造型与窄屏姓名优化

Status: complete

## Goal

给28种普通图鉴怪物增加物种化剪影，并让窄屏HUD长角色名能换行显示；保持战斗状态与交互不变。

## Phases

- [x] Phase 1: 复核48号实现、浏览器截图和28种普通怪物图鉴。
- [x] Phase 2: 为完整图鉴分类、Canvas轮廓差异和窄屏折行补回归，先观察预期失败。
- [x] Phase 3: 绘制新增物种轮廓并调整窄屏姓名与首领面板。
- [x] Phase 4: Chrome视觉验收和宽/窄屏检查。
- [x] Phase 5: 全量验证、设计记录、收尾临时QA。

## Current Phase

Complete. Final regression and isolated browser evidence recorded.

## Constraints

- 保留现有未提交和未跟踪修改，不执行 reset/clean，不覆盖旧exe或正式存档。
- 不改动Go战斗、存档、伤害、碰撞、远程/蓄力语义。
- 依据 `docs/superpowers/specs/2026-12-01-enemy-models-design.md`。

## Evidence

- 新增28种图鉴名称逐项分类和14类代表造型Canvas几何唯一性测试。
- Chrome隔离Canvas生成并目视检查28种剪影对照图；真实横扫、暂停后恢复、长名折行、320/390/844/1440布局、低动态稳定及错误0。
- Final suite: 144 Web tests; Go test/vet/build; JavaScript syntax and `git diff --check` all pass.
