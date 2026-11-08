# 《仙途》设计目录 v0.3

更新时间：2026-11-01。此目录为当前设计阅读入口；设计、实现和验证是三个独立状态。参考材料为用户本次提供的14张银河奶牛游戏指南截图与1～200级经验表，图片中的机制是参考资料，不自动成为本作要求。

## 阅读顺序与规则优先级

先读本目录，再读成长规范和系统映射，最后进入详细内容表与开发计划。同一条规则发生冲突时，用户最新明确要求优先，其次是本目录关联的新规范，再其次为旧 specs。旧稿不再单独充当实现依据，不移动或删除历史稿，以便追踪变更。

| 编号 | 设计分册 | 当前内容与状态 |
|---|---|---|
| 00 | 定位与项目边界 | [总计划](../superpowers/plans/2026-11-01-xiantu-project-roadmap.md)：浏览器仙侠放置 MMO；单行动、长期成长、市场分工；多人版另行验收 |
| 01 | 成长与经验 | [成长规范](01-progression.md)与[200级经验数据](data/experience-levels-1-200.csv)：累计经验、解锁等级、200级后延伸、存档迁移要求 |
| 02 | 采集与基础材料 | [七档内容](../superpowers/specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)与[浮动产量](../superpowers/specs/2026-11-01-variable-action-yields-design.md)：采药、伐灵木、采矿、灵兽饲育；高档主产物更稀缺 |
| 03 | 材料加工与装备生产 | [生产规范](02-production-and-economy.md)：原料／中间料／成品分层、炼器与织造边界、工具与储物器的分期范围 |
| 04 | 丹药、灵膳与茶饮 | [生产规范](02-production-and-economy.md)与[补给详稿](../superpowers/specs/2026-11-01-idle-specialization-queue-and-supplies-design.md)：即时恢复、持续料理与生产茶分开，不重复乘收益 |
| 05 | 点化、转化与回收 | [生产规范](02-production-and-economy.md)：现有精华转化、分解与后续变换操作；禁止无损循环和无限固定高价回收 |
| 06 | 祭炼与保护 | [指南适配决策](03-combat-tasks-market-and-guide-decisions.md)：当前＋5规则与未来＋20方案分开，按装备类型限制加成 |
| 07 | 角色、职业、装备 | [战斗图鉴](../superpowers/specs/2026-10-30-turn-combat-techniques-and-bestiary-design.md)与[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)：四维独立于兵修／游修／术修，换职业不重置四维 |
| 08 | 功法、触发器与战斗模型 | [战斗图鉴](../superpowers/specs/2026-10-30-turn-combat-techniques-and-bestiary-design.md)与[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)：命中、负抗、五行、优先级与恢复触发顺序 |
| 09 | 历练、首领与秘境 | [七档内容](../superpowers/specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)：七区普通战与首领；[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)区分未来组队秘境 |
| 10 | 吐纳与成长路线 | [七档内容](../superpowers/specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)：区域首领首胜解锁对应吐纳，选择一维专修；无吐纳等级准入 |
| 11 | 任务、委托、宗门 | [指南适配决策](03-combat-tasks-market-and-guide-decisions.md)：长期无期限目标、非强制每日任务、多人扩展的前置条件 |
| 12 | 交易与经济监测 | [生产规范](02-production-and-economy.md)：先完善挂单与事务，再做收购撮合；参考价不等于保证成交价 |
| 13 | 队列、离线、交互与素材 | [挂机详稿](../superpowers/specs/2026-11-01-idle-specialization-queue-and-supplies-design.md)、[UI规范](../superpowers/specs/2026-11-01-xiantu-ui-design.md)、[素材来源](../../web/assets/ATTRIBUTION.md)：水墨仙侠、独立物品图鉴、零库存隐藏 |
| 14 | 数据、迁移、数值验证 | [P0实施计划](../superpowers/plans/2026-11-01-xiantu-p0-foundation.md)、[闭环校验](../superpowers/specs/2026-10-31-idle-loop-audit.md)：确定性结算、测试与旧档保护 |

## 固定边界

- 80级是现有内容档位，不是等级上限；200级也不因此成为硬上限。
- 四维属于角色本体，不按职业分配或清零；战斗仍给四维及当前历练／流派经验。
- 历练无等级、战力或装备穿戴准入；普通战死亡等待180秒后继续。首领需该区十场普通胜利，首胜解锁对应吐纳。
- 七档普通采集主产量3～6／2～5／2～4／1～3／1～2／1／1，不回到高档大包膨胀。配方普通原料数字为实际件数。
- 材料不足后补采或交易是正常循环，不保证采集练级库存覆盖制作消耗。旧档也需要持续用途。
- 一人同时一个行动；离线窗口仍为8小时。参考截图的时长、付费槽位、失败清零与税率不自动照搬。

## 当前实施顺序

P0先实现新版经验查表、通用状态与存档迁移；P1交付山门无增益闭环；P2铺开七档内容与队列；P3验证低档用途、补给、触发器、模拟；P4细化加工、回收、任务及交易；P5再验收多人一致性。＋20祭炼、团队秘境、自动撮合等仅在明确后续数值与事务规则后上线。

每项机制都需列出输入、输出、时间、经验归属、失败结果、离线行为和消费去向；只有目录标题而无数据的机制不能标记完成。当前首页已接入真实结算，已实现范围、验证与保留边界见[可玩版本实装记录](05-live-implementation.md)。未来系统仍按此目录分期，不把设计标题当成已实现功能。

## 整体审核

[2026-11-01审核与优化记录](04-review-and-validation.md)列出已修正问题、验证证据和仍未闭合的实现项。
