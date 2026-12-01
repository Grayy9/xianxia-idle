# 《仙途》设计目录 v0.5

更新时间：2026-12-01。默认主入口[山海行](44-action-combat.md)：2D国风动作战斗、七档五境与局内随机祝福；[境中奇遇](45-room-encounters.md)加入行脚商、灵泉、藏匣、局内灵蕴与六件法器；[首领横扫](46-boss-sweep.md)、[初版UI/模型](47-visual-polish.md)与[境内指引/模型辨识度](48-model-readability.md)逐步细化招式、首领剪影、奇遇造型、行迹和手机操作。原有营地目录保留469物品、601行动、35怪物、52功法、21项修行历程、56种宗门委托、7项常规问道试炼及21项戒律挑战、4类三级洞府设施。此目录为当前设计阅读入口；设计、实现和验证是三个独立状态。参考材料为用户本次提供的14张银河奶牛游戏指南截图与1～200级经验表，图片中的机制是参考资料，不自动成为本作要求。

2026-11-30用户已授权修改战斗底层；[动作战斗说明](44-action-combat.md)优先定义新主模式，早期回合规则继续适用于营地挂机历练和问道试炼。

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
| 09 | 历练、首领与秘境 | [七档内容](../superpowers/specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)：七区普通战与首领；[问道试炼](41-wayfarer-trials.md)为独立单人三阵挑战；[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)区分未来组队秘境 |
| 10 | 吐纳与成长路线 | [七档内容](../superpowers/specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)：区域首领首胜解锁对应吐纳，选择一维专修；无吐纳等级准入 |
| 11 | 任务、委托、宗门 | [宗门委托](40-sect-commissions.md)：三长期槽、56种自选内容、声望称号；[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)保留后续商店与多人扩展边界 |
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

## 当前实现与验证状态

|状态|内容|证据入口|
|---|---|---|
|本轮更新|28种普通敌人新增物种化剪影，长角色名窄屏换行；Web144项、Chrome桌面/窄屏及全模型实测|[普通敌人模型与窄屏姓名](49-enemy-models.md)|
|本轮更新|七首领剪影与奇遇模型、境内行迹、周期/蓄力/收势HUD和低动态定位；Web142项、Chrome桌面/窄屏实测|[境内指引与模型辨识度](48-model-readability.md)|
|本轮更新|剑修动作与六类模型、五境氛围、稳定行程/首领HUD、真实功法状态、手机/低动态适配与135项Web|[UI与模型优化](47-visual-polish.md)|
|本轮更新|首领两普通后横扫、1.3秒蓄力、世界预警、跳跃/冲刺规避与JSON节奏恢复|[首领横扫](46-boss-sweep.md)|
|本轮更新|三类途中奇遇、局内灵蕴与六法器，冻结/防重/旧档兼容、键盘触控及五境验收|[境中奇遇](45-room-encounters.md)|
|已实装|Go权威50ms横版动作、七档五境、随机祝福与路线，键盘/触控、失焦暂停和刷新恢复|[动作核心](44-action-combat.md)|
|已实装|七档采集/加工/制作、独立装备、战斗与功法、八小时离线、六项队列、真实挂单交易|[实装记录](05-live-implementation.md)|
|已实装|材料来源导航、生产清单、替代配方、缺料恢复、队列编辑、收藏、装备比较与筛选|[06](06-production-navigation.md) 至 [19](19-equipment-management.md) 各轮记录|
|已实装|七区摘要、战斗遥测与服务端事件快照|[20](20-expedition-regions.md) 至 [23](23-authoritative-combat-events.md)|
|已实装|完整目录简介、万物图鉴、四步引导、离线战败报告、可复跑生产/战斗基线|[内容与体验更新](24-complete-content-refresh.md)|
|已实装|十二流派、七档装备负载及条件首领战固定种子筛查（100样本/场景；用于发现差异）|[十二流派筛查](31-branch-combat-screen.md)|
|已实装|怪物与物品来源显示掉率、平均胜利次数及100胜内至少掉落一次的概率，并说明胜场/实际耗时边界|[掉落期望说明](32-drop-expectation-guidance.md)|
|已实装|祭炼目标随轮询同步新装备，保留轮数/五行草稿并提示已消失目标|[祭炼目标实时同步](33-enhance-target-live.md)|
|已实装|常用配方与生产清单随库存变化更新材料缺口，同时保留键盘焦点|[生产列表焦点保持](34-live-production-list-focus.md)|
|已实装|配方收藏按钮轮询时复用节点；收藏状态变化后将焦点恢复到同一配方|[配方收藏焦点保持](35-recipe-favorite-focus.md)|
|已实装|键盘选择行动卡片后将焦点移至对应详情标题|[行动卡片键盘焦点](36-action-selection-focus.md)|
|本轮更新|战斗预设保存六个自动补给槽，并显示已选物品；旧预设保持现有补给|[战斗预设补给](37-battle-preset-supplies.md)|
|本轮更新|功法与补给页展示战斗预设摘要并支持快速载入，战斗锁定与缺失装备保持禁用|[补给页快速载入](38-technique-preset-quick-load.md)|
|本轮更新|三路线21项长期历程、一次性灵石与修为奖励、旧成果继承、实时进度和行动入口|[修行历程](39-cultivation-journeys.md)|
|本轮更新|56种自选交付／讨伐委托、三个无期限槽、八小时补槽、声望称号、离线进度和原子交付|[宗门委托](40-sect-commissions.md)|
|本轮更新|七档单人三阵连续试炼、阵间续航、最好回合、一次首通奖励与独立资格，战败恢复后结束|[问道试炼](41-wayfarer-trials.md)|
|本轮更新|守元／禁符／双戒21项戒律挑战，独立通关道印与最好成绩，禁用品不扣库存、配置保留，手机模式两列|[试炼戒律](42-trial-vows.md)|
|本轮更新|四类三级采集研习设施、材料与灵石营造、排他经验加成、旧等级防重、实时成本来源与小数经验修复|[洞府营造](43-homestead.md)|
|已验证|40类高阶/被动秘籍限量补给筛查及80级真实补货路线对照；持续补给的1440条路线全部取得手册并达到首领门槛|[高阶获取筛查](data/xiantu-technique-acquisition-2026-11.md) · [可持续路线](data/xiantu-sustainable-technique-acquisition-2026-11.md)|
|已验证|80级同种子持续刷普通怪与十胜后转刷首领路线对照（1440组配对路线；不调整掉率）|[普通怪/首领获取路线对照](data/xiantu-boss-technique-route-comparison-2026-11.md)|
|已实装|历练区域统一导航、跨区来源与返回、实时胜场/首领状态、轮询焦点保留|[历练交互优化](25-expedition-navigation-polish.md)|
|已实装|功法与六补给独立保存草稿、实时库存/余量、学习条件与战斗锁定|[功法补给优化](26-technique-supply-drafts.md)|
|已实装|仙市轮询保留购买数量/焦点、成交保留其他草稿、实时可售库存与原有交易限制|[仙市交互优化](27-market-live-drafts.md)|
|已实装|自动刷新与操作响应一致性、在途合并、过期响应屏蔽、GET超时及恢复|[请求一致性修复](28-request-consistency.md)|
|已实装|队列移除/排序/编辑核对完整快照，过期编辑保留草稿，轮询保留按钮焦点|[队列操作一致性](29-queue-operation-safety.md)|
|本轮更新|角色页保留独立草稿、实时穿戴与预设、条件提示、满十套同名覆盖|[本体配装优化](30-character-live-drafts.md)|
|仍需验证|从新角色到高阶秘籍的完整生命周期成本、祭炼/吐纳后成长与真实市场供需|[基线及边界](data/xiantu-balance-baseline-2026-11.md) · [可持续路线](data/xiantu-sustainable-technique-acquisition-2026-11.md)|
|明确延后|团队秘境、宗门聊天、账号找回、＋20保护祭炼、任务代币商店、自动撮合|[指南适配决策](03-combat-tasks-market-and-guide-decisions.md)|

早期P0～P5顺序保留在[11月1日项目路线图](../superpowers/plans/2026-11-01-xiantu-project-roadmap.md)中，作为历史设计。后续机制仍需定义输入、产出、时间、经验、失败、离线行为和消费去向；目录标题不代表实装。原始验收数量与历史测试记录按发生时间保留。

## 整体审核

[2026-11-01审核与优化记录](04-review-and-validation.md)列出已修正问题、验证证据和仍未闭合的实现项。
