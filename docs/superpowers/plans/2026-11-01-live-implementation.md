# 网站功能实装计划与进度

规格：docs/design/README.md。范围为已确定的七档单人生产／自动战斗／本地多人市场功能，不包含明确暂缓的＋20祭炼、团队秘境、账号找回和公网运营。

- [x] 内容目录：全部物品、行动、35怪物、功法、200级经验。
- [x] 战斗引擎：逐回合、命中负抗、MP、状态、死亡与撤退。
- [x] 持续成长与存档：新旧隔离迁移、随机状态、经验大数。
- [x] 行动结算：七档生产、工具茶饮、队列、预留、离线上限。
- [x] 装备功法与战斗接入：学习、配装、补给、首胜吐纳、预设。
- [x] 市场与HTTP：物品／实例交易、幂等结算、非法输入拒绝。
- [x] 实际网页：真实API接入，替换默认演示入口。
- [x] 审核、自动测试与浏览器端到端；记录能力边界和启动地址。

Ruling: 当前分支为codex/initial-game，保留本工作区未提交设计和素材；在原授权功能分支接入，不创建会遗漏未跟踪成果的平行工作树。
Ruling: 旧API作为未升级档兼容测试路径，新版玩家启用后不允许旧API同时生成收益；已有物品与市场挂单迁移后统一记账。
Ruling: 新版累计经验单独于旧修为，低阶旧采药按等级与进度映射，不能把已有修为发给全部技能。
Ruling: 不把未来未定概率、组队、＋20和手续费强制上线；不把普通预览点击计为游戏实现。

接口边界：internal/content提供只读目录；internal/battle提供可持久化逐回合战斗；internal/realm负责角色成长与行动；game.Store负责事务与迁移；server负责HTTP；web/play.*只接受服务端结果。


2026-11-02：内容、引擎、存档、市场、HTTP与正式页面已接入。go test ./... -count=1、go vet ./...、node语法及原规则测试通过。浏览器实际采集/炼丹/页面检查通过，最终历练回归通过，独立审查两项问题（护盾公式、武器功法相容）均补失败用例后修复，全量测试再次通过。
Ruling: 主动槽数使用当前指南适配目录的四槽，覆盖较早战斗稿中的三槽。
Ruling: 以初阶抄录和对应区域掉落补齐52种秘籍来源，独立掉率为初始数值，需要后续平衡。
Ruling: 所有原有未提交设计和素材保留；不创建提交或推送，不把未来未定系统假装实装。

Final: fixed shield/shield20 catalog mapping — TestPlayerShieldTechniquesUseDamageBasedShield RED→GREEN.
Final: fixed weapon compatibility — TestWeaponCompatibility and TestEncounterIgnoresIncompatiblePersistedTechniques RED→GREEN; full suite green.
