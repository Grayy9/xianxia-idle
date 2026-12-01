# 发现

- play.js 点击命令处理结尾对character/techniques/market无条件renderView，失败也重绘；功法优先级、被动和六补给的未保存选择被初始化覆盖。
- renderTechniques只在进入/命令结束生成库存，updateLive不更新其列表；采集/生产所得秘籍及战斗补给消耗不会实时可见。
- realm学习条件：主动对应Branches，passive的body/spirit映射physique/mind；学会只需等级和秘籍，不要求武器相容。携带主动要求已知、非重复、最多4、武器相容。
- 准备/交战/复活期间不能改loadout/passives/consumable；生产期间允许。物品数量0也可配置，应明确未备货，不能擅自增加库存准入。
