# 《仙途》全量内容更新与体验优化实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 完成当前可玩版的离线摘要正确性、469项内容完整性、全图鉴、可复现平衡基线及入门与文档收尾。

**Architecture:** 继续使用 Go 内容目录和现有 Python 生成器作为内容单一来源。扩展 `ProductionGuide` 提供可测试的图鉴索引，现有 API/存档和战斗引擎负责权威状态。模拟调用真实 `realm.Advance` 与目录配置，不另实现游戏规则。

**Tech Stack:** Go 1.25, Python 3, HTML/CSS/原生 JavaScript, Node.js 测试。

**Spec:** `docs/superpowers/specs/2026-11-21-xiantu-complete-content-refresh-design.md`

## Global Constraints

- 不改变稳定物品、行动、怪物与功法 ID，也不更改存档格式或既有经济/战斗数值。
- 保留当前所有未提交的代码、文档、图片与生成器扩展；禁止 reset、clean、回退整文件。
- 市场模拟不得捏造价格或无限库存；仅用真实挂单验证交易事务。
- 战斗模拟使用阶段自给/同档优化两套配置，每阶段各用1000个固定种子，不引入未来地区资源。
- 新内容文案来自项目生成器/目录，不在前端多处重复硬编码。
- 所有代码行为遵循测试先行；每个阶段单独验证后继续。

## Review Focus

- 30秒离线报告边界、战败/重复刷新/重启是否保留准确差值。
- 旧JSON存档遇到新增可选介绍字段时仍可加载，内容生成器连续两次运行结果稳定。
- 未获得、已获得、来源未解锁、无直接来源四种图鉴状态显示准确，过滤不漏条目。
- 缺材料、随机掉落和跨地点原料仍按真实规则显示；市场缺货不被模拟器算成可采购。
- 390px视口与长中文条目可读，图鉴对话框和当前操作可用键盘访问。

---

## 文件结构与责任

- `internal/game/world.go`：离线结算差值计算。
- `internal/game/world_test.go`：离线摘要单元与存档行为回归。
- `internal/content/generate.py`：现有内容装配入口；继续调用已扩充的地点生成模块。
- `internal/content/descriptions.py`（新增）：基于物品字段、所属档位/流派、实际来源与用途生成可审核的中文介绍；补充怪物、功法战术简介。
- `internal/content/catalog.json`：生成器输出的当前完整目录。
- `internal/content/types.go`：怪物与功法的可选介绍字段。
- `internal/content/catalog_test.go`：全目录描述、引用、来源与消费关系验证。
- `web/production-guide.js`：无DOM的图鉴索引/筛选和可获得状态计算。
- `web/production-guide.test.cjs`：真实目录状态与最小夹具的图鉴查询测试。
- `web/play.js`、`web/play.html`、`web/play.css`：图鉴入口、详情导航、入门引路卡与响应式状态。
- `internal/realm` 测试：真实引擎固定种子生产/战斗负载。
- `docs/design/data/`：可复跑的平衡基线结果及运行参数。
- `docs/design/README.md`、`docs/design/05-live-implementation.md`、`README.md`：当前实装/待模拟/延后状态和验证入口。

### Task 1: 修复离线摘要战败统计

**Files:** `internal/game/world.go`, `internal/game/world_test.go`

- [x] 在 `advanceWorld` 测试中加入结算前存档死亡数的夹具断言，保留已有 `TestOfflineSummaryReportsNewDefeatsWithoutReplayingThem` 的重放检查。
- [x] 运行 `go test ./internal/game -run TestOfflineSummaryReportsNewDefeatsWithoutReplayingThem -count=1`，确认当前代码按预期失败。
- [x] 最小实现：在 `realm.Advance` 前读取 `Deaths`，之后把角色累计差值赋给 `OfflineSummary.Deaths`。
- [x] 新增 Store 级离线报告用例，推进超过30秒、产生一场战败并刷新/重开存档，确认保存的报告为1且普通刷新不重报。
- [x] 运行 `go test ./internal/game -run 'TestOfflineSummary|TestLastOffline' -count=1`。

### Task 2: 完整内容简介与目录校验

**Files:** `internal/content/descriptions.py`, `internal/content/generate.py`, `internal/content/types.go`, `internal/content/catalog.json`, `internal/content/catalog_test.go`

- [x] 先添加失败测试：469个物品、35个怪物与52门功法的 `description` 均非空、长度有界；介绍能引用真实玩法属性而不创建新机制。
- [x] 运行 `go test ./internal/content -run TestCatalogDescriptionsComplete -count=1`，确认缺项失败。
- [x] 实现生成器的内容说明装配：保留已有手写描述，为缺省的药材/兽材/木矿、加工料、装备、工具、补给与秘籍生成结合实际名称、属性、来源/用途的短介绍；怪物/功法简介据实际攻击、抗性、效果和流派字段生成。
- [x] 将 `description` 作为 Monster/Technique 可选JSON字段，保持旧数据可解码。
- [x] 从项目根目录运行 `python internal/content/generate.py`，随后再次运行并确认 `catalog.json` 无差异。
- [x] 运行内容测试和全量引用/消费测试。

### Task 3: 全目录可搜索图鉴

**Files:** `web/production-guide.js`, `web/production-guide.test.cjs`, `web/play.js`, `web/play.html`, `web/play.css`

- [x] 先给 `ProductionGuide` 增加失败测试：对真实目录能索引每个物品ID一次；对词条/分类/档位筛选能稳定返回；物品状态区分持有、当前可获取、来源未解锁、目录无来源。
- [x] 运行 `node web/production-guide.test.cjs`，确认新查询函数缺失时测试失败。
- [x] 实现 `catalogEntries(catalog, player, filters)`，按真实直接/随机/周期/怪物来源与当前技能、首胜状态推导可获取状态；搜索名称、描述、ID，过滤类型与档位。
- [x] 在导航添加“万物图鉴”，支持全部469项、分类/档位/搜索和状态标签，条目复用现有物品详情；来源、配方和装备详情保持现有跳转行为。
- [x] 新手引路增加可关闭的四项入口：完成一轮采集、制作物品、装备/配置补给、安排有限行动开始历练；不增加存档字段、不强制完成。
- [x] 验证旧存档无新增字段时页面正常；检查图鉴空态、长名称、390px无横向溢出与键盘焦点。

### Task 4: 固定种子生产/战斗基线

**Files:** `internal/realm/balance_test.go`（新增）, `docs/design/data/xiantu-balance-baseline-2026-11.md`（新增）

- [x] 添加真实 realm 引擎可复跑测试/报告器，种子、目录档位、角色配置与样本量写入输出。
- [x] 生产负载遍历七档采集→加工→成品/补给，记录真实掉落、时长、材料短缺、经验、灵石和成品；不从市场假设购入资源。
- [x] 战斗负载为七区阶段自给与同档优化配置，各跑1000固定种子，记录胜率、完成/撤退、战败等待、补给消耗和奖励；不预设未来区域材料/秘籍。
- [x] 运行模拟两次，确认报告输出一致，并核对未改写目录数字。
- [x] 若出现实际问题，只把具体受影响ID、原值、预期、测试证据写成待评审调值建议；本轮不无证据改平衡数值。

### Task 5: 版本入口、文档和最终验收

**Files:** `README.md`, `docs/design/README.md`, `docs/design/05-live-implementation.md`, `docs/design/24-complete-content-refresh.md`

- [x] 设计首页使用当前目录规模和日期，分列实装、待模拟、暂缓内容；保留已发生验收历史与早期数字，并清楚标注时间点。
- [x] 实装记录增加本轮增量，不覆盖旧日志。
- [x] README 明确全图鉴和内容完整性范围，补齐前端测试命令和模拟基线入口。
- [x] 运行 `go test ./... -count=1`、`go vet ./...`、`go build ./...`、`node --check web/play.js`、全部 `web/*.test.cjs` 与 `web/ui-rules.test.cjs`。
- [x] 启动隔离数据的本地服务，浏览器验收新手四步、万物图鉴与离线回顾；检查桌面和390px移动端，无脚本异常。
- [x] 汇报模拟边界与任何仅能作为建议、尚未实施的数值改动。



## 2026-11-21 执行裁决与验收

- 已恢复上一轮Task 2/3工作区初稿并续作，未重复覆盖内容扩展或清理历史文件。
- 战斗两配置具体落实为上档三件基础剑修装备与本档三件加可制作补给；均只用可抄录青锋式、无稀有秘籍和祭炼授予，不声称全局最优。装备/补给全部实采实制，准备预算/阶段经验明示。详见[本轮记录](../../design/24-complete-content-refresh.md)。
- 70,000独立单场及14,000连续十胜路线完成，最终两次报告SHA256相同。配装/秘籍/生命周期验证仍有明确范围边界，未据样本调整目录数值。
- 独立审阅的两项P2已按RED/GREEN或浏览器复现修复并复核通过；登录前角色未初始化异常另有实际脚本启动回归。
- 最终Go全套、vet、build、JS语法、20项Node测试与UI规则脚本通过；真实主流程、离线保存、桌面/390px图鉴、键盘焦点、首次登录无脚本异常完成验收。
- 所有修改保留在现有功能分支；未提交、推送或合并用户先前工作。现有计划与审计记录继续保留，便于后续迭代。
