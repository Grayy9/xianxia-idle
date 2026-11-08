# 《仙途》P0 结算基础 Implementation Plan

> 2026-11-01 调研补充：后续扩展约束见[长期挂机补充设计](../specs/2026-11-01-idle-specialization-queue-and-supplies-design.md)：目录与存档为稳定行动 ID、增益快照、整数余量和顺序队列预留字段；P0 不需要一次交付完整工具、茶饮和熟练度。

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为七档内容建立可校验配置、持续成长、可重放行动结算与版本化存档，保留现有本地玩法入口。

**Architecture:** 从现有 `Store` 提取独立规则模块，由同一推进函数服务在线、离线与后续模拟。配置先验证再使用；时钟与随机状态显式传入，提交状态后才更新快照。

**Tech Stack:** Go 1.25、标准库、JSON 配置与本地存档、现有 HTTP 和网页。

**Spec:** [项目总计划](2026-11-01-xiantu-project-roadmap.md)、[持续成长设计](../specs/2026-11-01-persistent-idle-mmo-economy-design.md)、[七档设计](../specs/2026-10-30-complete-idle-content-levels-1-to-80-design.md)。

## Global Constraints

- 80 级不是等级上限；四维与职业无绑定，区域无等级准入。
- 同一角色同时一个行动，离线最多补算 8 小时。
- 材料不足是暂停条件，不能免费完成制作；每项经验归属于实际动作。
- 不改动或提交真实 `data/state.json`；使用测试存档验证迁移。
- P0 不开放公网，不更换现有 HTTP 技术栈。

## Review Focus

- 旧档缺少版本及行动字段必须保留角色与挂单，而非清空。
- 重复推进同一时间段不能复制产物、经验或随机结果。
- 一轮中途切换或重启不能重复扣材料，也不能丢失预留。
- 79→80→81、一次跨多级以及数值溢出必须有确定结果。
- 配置非法引用或加载失败必须在修改玩家状态之前拒绝。

## 文件与接口边界

现有 `internal/game/game.go` 保留 Store 门面、旧字段兼容与快照；新增文件只拆出本阶段所需职责。

| 新文件 | 职责与拟定接口 |
|---|---|
| `internal/game/catalog.go` | `LoadCatalog(data []byte) (Catalog, error)`；以稳定字符串 ID 定义 ItemDef、ActionDef；ActionDef 含时长、技艺经验、输入输出与档位要求 |
| `internal/game/progression.go` | `RequiredXP(track Track, level int) (*big.Int, error)`；`GainXP(progress Progress, delta *big.Int) (Progress, error)`；Progress 含等级和十进制经验余量，继续升至 81 及以后 |
| `internal/game/action.go` | `AdvanceAction(state ActionState, until time.Time, catalog Catalog) (ActionState, []Settlement, error)`；状态含库存、预留、当前轮进度与已结算时间；不读系统时钟 |
| `internal/game/migration.go` | `MigrateSave(data []byte, at time.Time) ([]byte, error)`；旧结构转版本化结构，迁移日志可审阅 |
| `internal/game/*_test.go` | 对应规则、重放与迁移测试；使用注入时间，不依靠等待 |

P0 对新经验使用标准库 `math/big` 并以十进制字符串存储，避免指数成长过早溢出；前端不将其当浮点数解析。生命、伤害与库存仍需在各自实现任务明确范围，不能因为经验支持大数就宣称所有数值无限。技艺、四维、历练与流派共同使用 `docs/design/data/experience-levels-1-200.csv` 的累计阈值；RequiredXP 返回相邻累计值之差，200级后按成长规范的大整数8%延伸。熟练度与修为不套此表。

### Task 1：配置与引用校验

Files：新增 `catalog.go`、`catalog_test.go`、`content/catalog.json`；后者先提供与现有草药、丹药兼容的最小定义，不假装七档已全部录入。

- [ ] 写失败测试 `TestCatalogRejectsMissingInputItem`、`TestCatalogRejectsNonpositiveDuration`、`TestCatalogRejectsDuplicateID`，断言返回错误；`TestCatalogLoadsLegacyHerb` 断言 herb ID 保留。
- [ ] 运行 `go test ./internal/game -run TestCatalog -count=1`，确认在实现前失败。
- [ ] 实现 LoadCatalog 与校验，输入输出数量必须为正；门槛字段用于生活行动，不用于区域；非法配置不返回部分可用目录。
- [ ] 重跑上述命令通过，保存独立提交；本任务不改真实存档。

### Task 2：成长与数值表示

新增依据：[成长规范](../../design/01-progression.md)。CSV共200行，累计值必须递增；缺行、重复等级、非法数值在修改存档前拒绝。测试100级累计10000000、125级100000000、200级100000000000，并验证阈值前后及201级继续升级。

Files：新增 `progression.go`、`progression_test.go`。消费 Task 1 的技艺标识；提供 RequiredXP、GainXP 给后续结算。

- [ ] 写失败测试：生活等级 1 需求为 33、79 为 148994；生活等级 80 获足额经验后变 81；一次发放两级需求加 7 后保留余量 7；负经验拒绝且输入状态不变；100／150／200 级需求严格递增且为正。
- [ ] 运行 `go test ./internal/game -run 'TestRequiredXP|TestGainXP' -count=1`，确认失败。
- [ ] 实现累计经验表查找、200级后延伸与余量升级；不得修改输入 big.Int 的底层值，错误时不产生半更新状态。
- [ ] 重跑测试通过，保存独立提交。

### Task 3：通用行动推进

Files：新增 `action.go`、`action_test.go`；暂以采集及计时制作验证状态机，不在 P0 伪造完整战斗实现。

- [ ] 写失败测试：6 秒动作在第 5 秒无产物、第 6 秒恰一份；重复推进第 6 秒状态不变；一次推进 12 秒与两次各 6 秒相同；缺料不启动；预留后取消完整返还；8 小时外不再增加离线收益；逆向时间拒绝。
- [ ] 运行 `go test ./internal/game -run TestAdvanceAction -count=1`，确认失败。
- [ ] 实现 AdvanceAction；使用 Task 1 目录和 Task 2 成长；状态预留及结算以独立结果返回，调用方仅在成功持久化后提交。
- [ ] 重跑通过并提交。记录后续战斗阶段如何扩展准备／复活状态，战斗随机游标的持久化测试随 P1 战斗实现，P0 不宣称已完成随机战斗重放。

### Task 4：存档迁移与 Store 接入

Files：新增 `migration.go`、`migration_test.go`；修改 `game.go`、`game_test.go`；必要时调整 `internal/server/server_test.go` 快照断言，保留旧 HTTP 路径。

- [ ] 写失败测试：无版本旧档保留玩家库存、经验、挂单及所有权；先结算迁移时间前旧规则完整行动，再保存新版本；二次加载不重复结算；损坏存档返回错误；写入失败时内存状态不提前变更。
- [ ] 运行 `go test ./internal/game -run 'TestMigrate|TestStore' -count=1`，确认新增断言失败。
- [ ] 实现迁移与 Store 适配。旧周期正在进行的一轮按旧规则完成一次再切换；不要由迁移凭空发首领首胜。保存原子替换与备份策略；仅在持久化成功后返回成功。
- [ ] 执行 `go test ./...`、`go vet ./...`；在支持的工具链执行 `go test -race ./...`。若环境不支持 race，记录限制并在支持环境补跑，不能标作通过。
- [ ] 使用测试存档启动浏览器核对创建、挂机、炼丹及双角色市场，记录实际结果后提交。P0 只对新基础模块及兼容路径放行，七档和首领等待 P1／P2。

## 阶段结束记录

记录配置版本、测试命令与结果、迁移前后样本摘要、存档恢复结果和下一阶段接口差异。Task 1～4 均完成后才将 P0 改为完成；本计划编写时全部未执行。
