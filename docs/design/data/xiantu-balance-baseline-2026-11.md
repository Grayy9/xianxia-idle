# 《仙途》固定种子基线 · 2026-11-21
目录SHA256（Go序列化）：`5a5a208b092d0987c475e8a468b1d7f22b12d745ad786657f6ed1e5b2aaf9bcd`。物品 469 / 行动 601 / 怪物 35 / 功法 52。

使用真实 realm.Command / Advance；时间步进到下一服务端事件，不复制战斗公式。七档四维、流派与技艺统一设为对应档位累计经验阈值；不代表从一级练到该档位的时间。阶段自给配上档剑/重甲/气血佩饰（1档用本档）；同档补给配本档三件与20份本档灵膳、符箓、回灵露。所有装备与补给通过真实采集/制作取得，起始灵石预算1000000，准备成本另列；不假设市场供货。均仅学习可抄录的青锋式，无祭炼或稀有秘籍，不声称全局最优。
每档/每套配置/每只普通怪与首领各1000固定种子；种子 xiantu-balance-v1/档位/样本/怪物ID，两套共享种子。单场准备前按未启用灵膳的上限满血满蓝；灵膳在开场提高上限，当前血量按实际引擎保留；首领独立测试预置该区十胜门槛，只报告条件胜率。失败记录强制180秒复活成本，单场不重试。另按四怪轮换实跑十胜路线，每种子最多40次尝试或3600秒；保留血蓝、成长、补给和战败重试，超界记未完成，不换算虚构的十胜时间。
## 七档生产

每档种子 xiantu-production-v1/档位；目标：灵锭路线剑1件、板材/绒布/灵膳/符箓/回灵露各至少2份。递归补足真实缺料；随机多产与周期副产保留。缺料补采次数表示准备需求，非程序失败。经验是相对初始档位阈值的净增量。

|档位|秒数|灵石净变|武器件数|缺料补采/加工次数|技艺经验净增|
|---|---:|---:|---:|---:|---|
|1|115|-1|1|16|`{"alchemy":"12","beast":"11","cooking":"5","herb":"17","mining":"11","smithing":"24","tailoring":"8","talisman":"6","wood":"11"}`|
|10|231|-5|1|25|`{"alchemy":"30","beast":"55","cooking":"8","herb":"31","mining":"25","smithing":"72","tailoring":"33","talisman":"15","wood":"17"}`|
|20|304|-20|1|25|`{"alchemy":"48","beast":"67","cooking":"15","herb":"51","mining":"28","smithing":"120","tailoring":"95","talisman":"24","wood":"56"}`|
|35|512|-80|1|32|`{"alchemy":"66","beast":"110","cooking":"18","herb":"98","mining":"104","smithing":"384","tailoring":"207","talisman":"33","wood":"104"}`|
|50|710|-300|1|36|`{"alchemy":"84","beast":"216","cooking":"60","herb":"178","mining":"126","smithing":"648","tailoring":"447","talisman":"42","wood":"219"}`|
|65|1343|-1100|1|53|`{"alchemy":"102","beast":"448","cooking":"64","herb":"440","mining":"416","smithing":"1664","tailoring":"847","talisman":"51","wood":"332"}`|
|80|1948|-4000|1|49|`{"alchemy":"132","beast":"500","cooking":"50","herb":"548","mining":"574","smithing":"3168","tailoring":"1599","talisman":"66","wood":"458"}`|

<details><summary>1档真实轮数与剩余库存</summary>

轮数：`{"beast_1":1,"brew_herbal_potion_1":2,"cooking_1":1,"gather_beast_fiber_1":1,"gather_herb_leaf_1":1,"gather_herb_root_1":1,"gather_ore_flux_1":1,"gather_wood_soft_1":1,"herb_1":1,"mine_weapon_sword_1":1,"ore_1":1,"saw_timber_board_1":1,"smelt_ingot_1":1,"talisman_1":1,"weave_beast_cloth_1":1,"wood_1":1}`

库存：`{"beast_1":1,"beast_cloth_1":2,"beast_fiber_1":3,"food_1":2,"herb":3,"herb_leaf_1":1,"herb_root_1":4,"herbal_potion_1":2,"ingot_1":0,"ore_1":3,"ore_flux_1":4,"talisman_1":2,"timber_board_1":3,"wood_1":0,"wood_soft_1":2}`

</details>


<details><summary>10档真实轮数与剩余库存</summary>

轮数：`{"beast_1":1,"beast_10":4,"brew_herbal_potion_10":2,"cooking_10":1,"craft_thread":1,"gather_beast_fiber_10":2,"gather_herb_leaf_1":1,"gather_herb_leaf_10":1,"gather_herb_root_10":1,"gather_ore_flux_10":1,"gather_wood_soft_10":1,"herb_10":1,"mine_weapon_sword_10":1,"ore_10":2,"saw_timber_board_10":1,"smelt_ingot_10":2,"talisman_10":1,"weave_beast_cloth_10":1,"wood_10":1}`

库存：`{"beast_1":4,"beast_10":4,"beast_cloth_10":2,"beast_fiber_10":3,"food_10":3,"fur":1,"herb_10":1,"herb_leaf_1":1,"herb_leaf_10":0,"herb_root_10":3,"herbal_potion_10":2,"ingot_10":1,"ore_10":0,"ore_flux_10":0,"talisman_10":4,"thread":10,"timber_board_10":2,"wood_10":0,"wood_soft_10":1}`

</details>


<details><summary>20档真实轮数与剩余库存</summary>

轮数：`{"beast_10":3,"beast_20":1,"brew_herbal_potion_20":2,"cooking_20":1,"craft_thread":1,"gather_beast_fiber_20":2,"gather_herb_leaf_10":1,"gather_herb_leaf_20":1,"gather_herb_root_20":1,"gather_ore_flux_20":1,"gather_wood_soft_20":2,"herb_20":1,"mine_weapon_sword_20":1,"ore_20":1,"saw_timber_board_20":1,"smelt_ingot_20":1,"talisman_20":1,"weave_beast_cloth_20":2,"wood_20":2}`

库存：`{"beast_10":0,"beast_20":2,"beast_cloth_20":2,"beast_fiber_20":0,"food_20":3,"fur":1,"herb_20":1,"herb_leaf_10":3,"herb_leaf_20":0,"herb_root_20":1,"herbal_potion_20":2,"ingot_20":0,"ore_20":1,"ore_flux_20":1,"talisman_20":4,"thread":9,"timber_board_20":2,"wood_20":1,"wood_soft_20":3}`

</details>


<details><summary>35档真实轮数与剩余库存</summary>

轮数：`{"beast_10":3,"beast_35":1,"brew_herbal_potion_35":2,"cooking_35":1,"craft_thread":1,"gather_beast_fiber_35":3,"gather_herb_leaf_20":1,"gather_herb_leaf_35":2,"gather_herb_root_35":1,"gather_ore_flux_35":2,"gather_wood_soft_35":2,"herb_35":1,"mine_weapon_sword_35":1,"ore_35":3,"saw_timber_board_35":1,"smelt_ingot_35":2,"talisman_35":1,"weave_beast_cloth_35":2,"wood_35":3}`

库存：`{"beast_10":1,"beast_35":0,"beast_cloth_35":2,"beast_fiber_35":1,"food_35":3,"fur":1,"herb_35":1,"herb_leaf_20":1,"herb_leaf_35":0,"herb_root_35":1,"herbal_potion_35":2,"ingot_35":1,"ore_35":0,"ore_flux_35":0,"talisman_35":4,"thread":10,"timber_board_35":2,"wood_35":0,"wood_soft_35":0}`

</details>


<details><summary>50档真实轮数与剩余库存</summary>

轮数：`{"beast_10":3,"beast_50":2,"brew_herbal_potion_50":2,"cooking_50":2,"craft_thread":1,"gather_beast_fiber_50":4,"gather_herb_leaf_35":1,"gather_herb_leaf_50":2,"gather_herb_root_50":1,"gather_ore_flux_50":2,"gather_wood_soft_50":3,"herb_50":2,"mine_weapon_sword_50":1,"ore_50":2,"saw_timber_board_50":1,"smelt_ingot_50":1,"talisman_50":1,"weave_beast_cloth_50":2,"wood_50":4}`

库存：`{"beast_10":1,"beast_50":0,"beast_cloth_50":3,"beast_fiber_50":0,"food_50":2,"fur":1,"herb_50":0,"herb_leaf_35":1,"herb_leaf_50":0,"herb_root_50":0,"herbal_potion_50":2,"ingot_50":0,"ore_50":0,"ore_flux_50":1,"talisman_50":3,"thread":10,"timber_board_50":2,"wood_50":0,"wood_soft_50":1}`

</details>


<details><summary>65档真实轮数与剩余库存</summary>

轮数：`{"beast_10":3,"beast_65":4,"brew_herbal_potion_65":2,"cooking_65":2,"craft_thread":1,"gather_beast_fiber_65":6,"gather_herb_leaf_50":2,"gather_herb_leaf_65":4,"gather_herb_root_65":2,"gather_ore_flux_65":4,"gather_wood_soft_65":3,"herb_65":3,"mine_weapon_sword_65":1,"ore_65":6,"saw_timber_board_65":1,"smelt_ingot_65":2,"talisman_65":1,"weave_beast_cloth_65":2,"wood_65":5}`

库存：`{"beast_10":2,"beast_65":0,"beast_cloth_65":2,"beast_fiber_65":0,"food_65":4,"fur":1,"herb_65":0,"herb_leaf_50":1,"herb_leaf_65":0,"herb_root_65":0,"herbal_potion_65":2,"ingot_65":2,"ore_65":0,"ore_flux_65":0,"talisman_65":2,"thread":10,"timber_board_65":3,"wood_65":0,"wood_soft_65":0}`

</details>


<details><summary>80档真实轮数与剩余库存</summary>

轮数：`{"beast_10":3,"beast_80":2,"brew_herbal_potion_80":2,"cooking_80":1,"craft_thread":1,"gather_beast_fiber_80":6,"gather_herb_leaf_65":2,"gather_herb_leaf_80":4,"gather_herb_root_80":2,"gather_ore_flux_80":4,"gather_wood_soft_80":3,"herb_80":2,"mine_weapon_sword_80":1,"ore_80":6,"saw_timber_board_80":1,"smelt_ingot_80":2,"talisman_80":1,"weave_beast_cloth_80":2,"wood_80":5}`

库存：`{"beast_10":2,"beast_80":0,"beast_cloth_80":3,"beast_fiber_80":0,"food_80":2,"fur":1,"herb_80":0,"herb_leaf_65":0,"herb_leaf_80":0,"herb_root_80":0,"herbal_potion_80":2,"ingot_80":2,"ore_80":0,"ore_flux_80":0,"talisman_80":4,"thread":7,"timber_board_80":3,"wood_80":0,"wood_soft_80":0}`

</details>

## 战斗准备

准备使用独立固定种子 xiantu-prepare-v1/档位；制作后将经验固定回该档位，防止准备阶段经验混入战斗比较。所有成品无未来地区材料。

|档位|配置|准备秒数|灵石消耗|气血/灵力|
|---|---|---:|---:|---|
|1|阶段自给|114|6|112/38|
|1|同档补给|558|6|112/38|
|10|阶段自给|114|6|220/110|
|10|同档补给|767|30|240/110|
|20|阶段自给|116|30|360/190|
|20|同档补给|1009|120|400/190|
|35|阶段自给|170|120|580/310|
|35|同档补给|1733|480|640/310|
|50|阶段自给|254|480|820/430|
|50|同档补给|2374|1800|900/430|
|65|阶段自给|327|1800|1080/550|
|65|同档补给|3764|6600|1180/550|
|80|阶段自给|503|6600|1360/670|
|80|同档补给|5554|24000|1500/670|

## 独立单场

伤亡等待为所有样本强制等待合计；耗补给为实际消耗物品份数（灵膳一份可续10场）；奖励为全部样本累计。

|档位|配置|敌人ID|胜/败/撤退|胜率|平均秒|P50/P95秒|复活等待秒|耗补给|灵石/修为/历练XP|
|---|---|---|---|---:|---:|---|---:|---:|---|
|1|阶段自给|combat_1_1|1000/0/0|100.0%|8.90|9/11|0|0|2000/2000/3000|
|1|阶段自给|combat_1_2|1000/0/0|100.0%|11.48|11/15|0|0|2000/2000/3000|
|1|阶段自给|combat_1_3|1000/0/0|100.0%|8.84|9/11|0|0|2000/2000/3000|
|1|阶段自给|combat_1_4|1000/0/0|100.0%|8.97|9/11|0|0|2000/2000/3000|
|1|阶段自给|boss_1|17/983/0|1.7%|20.84|21/24|176940|0|136/102/204|
|1|同档补给|combat_1_1|1000/0/0|100.0%|8.90|9/11|0|2000|2000/2000/3000|
|1|同档补给|combat_1_2|1000/0/0|100.0%|11.48|11/15|0|2000|2000/2000/3000|
|1|同档补给|combat_1_3|1000/0/0|100.0%|8.84|9/11|0|2000|2000/2000/3000|
|1|同档补给|combat_1_4|1000/0/0|100.0%|8.97|9/11|0|2000|2000/2000/3000|
|1|同档补给|boss_1|501/499/0|50.1%|25.47|25/29|89820|2017|4008/3006/6012|
|10|阶段自给|combat_10_1|948/52/0|94.8%|13.41|13/16|9360|0|9480/7584/14220|
|10|阶段自给|combat_10_2|231/769/0|23.1%|15.12|15/17|138420|0|2310/1848/3465|
|10|阶段自给|combat_10_3|912/88/0|91.2%|13.58|14/15|15840|0|9120/7296/13680|
|10|阶段自给|combat_10_4|945/55/0|94.5%|13.61|13/16|9900|0|9450/7560/14175|
|10|阶段自给|boss_10|0/1000/0|0.0%|16.43|16/18|180000|0|0/0/0|
|10|同档补给|combat_10_1|1000/0/0|100.0%|12.21|12/15|0|2000|10000/8000/15000|
|10|同档补给|combat_10_2|1000/0/0|100.0%|15.58|15/18|0|2000|10000/8000/15000|
|10|同档补给|combat_10_3|1000/0/0|100.0%|13.28|13/16|0|2000|10000/8000/15000|
|10|同档补给|combat_10_4|1000/0/0|100.0%|13.29|13/17|0|2000|10000/8000/15000|
|10|同档补给|boss_10|0/1000/0|0.0%|19.23|18/23|180000|2000|0/0/0|
|20|阶段自给|combat_20_1|199/801/0|19.9%|16.54|16/18|144180|0|7960/3980/11940|
|20|阶段自给|combat_20_2|710/290/0|71.0%|17.51|18/19|52200|0|28400/14200/42600|
|20|阶段自给|combat_20_3|570/430/0|57.0%|17.06|17/18|77400|0|22800/11400/34200|
|20|阶段自给|combat_20_4|0/1000/0|0.0%|16.55|16/18|180000|0|0/0/0|
|20|阶段自给|boss_20|0/1000/0|0.0%|19.28|19/21|180000|0|0/0/0|
|20|同档补给|combat_20_1|1000/0/0|100.0%|16.44|16/19|0|2000|40000/20000/60000|
|20|同档补给|combat_20_2|1000/0/0|100.0%|15.35|15/18|0|2000|40000/20000/60000|
|20|同档补给|combat_20_3|1000/0/0|100.0%|15.50|15/18|0|2000|40000/20000/60000|
|20|同档补给|combat_20_4|945/55/0|94.5%|19.68|20/22|9900|2000|37800/18900/56700|
|20|同档补给|boss_20|0/1000/0|0.0%|21.19|21/22|180000|2000|0/0/0|
|35|阶段自给|combat_35_1|42/958/0|4.2%|19.43|19/21|172440|0|6720/2100/9240|
|35|阶段自给|combat_35_2|0/1000/0|0.0%|19.36|19/21|180000|0|0/0/0|
|35|阶段自给|combat_35_3|53/947/0|5.3%|19.43|19/21|170460|0|8480/2650/11660|
|35|阶段自给|combat_35_4|0/1000/0|0.0%|18.35|18/20|180000|0|0/0/0|
|35|阶段自给|boss_35|0/1000/0|0.0%|19.28|19/21|180000|0|0/0/0|
|35|同档补给|combat_35_1|1000/0/0|100.0%|20.45|20/24|0|2000|160000/50000/220000|
|35|同档补给|combat_35_2|1000/0/0|100.0%|24.30|24/27|0|2000|160000/50000/220000|
|35|同档补给|combat_35_3|1000/0/0|100.0%|21.09|21/25|0|2000|160000/50000/220000|
|35|同档补给|combat_35_4|989/11/0|98.9%|24.11|24/27|1980|2000|158240/49450/217580|
|35|同档补给|boss_35|0/1000/0|0.0%|21.59|21/24|180000|2000|0/0/0|
|50|阶段自给|combat_50_1|19/981/0|1.9%|22.43|22/24|176580|0|11400/2090/13300|
|50|阶段自给|combat_50_2|0/1000/0|0.0%|22.36|22/24|180000|0|0/0/0|
|50|阶段自给|combat_50_3|16/984/0|1.6%|22.49|22/24|177120|0|9600/1760/11200|
|50|阶段自给|combat_50_4|0/1000/0|0.0%|22.35|22/24|180000|0|0/0/0|
|50|阶段自给|boss_50|0/1000/0|0.0%|19.30|19/21|180000|0|0/0/0|
|50|同档补给|combat_50_1|1000/0/0|100.0%|23.96|24/28|0|2000|600000/110000/700000|
|50|同档补给|combat_50_2|1000/0/0|100.0%|27.35|27/30|0|2000|600000/110000/700000|
|50|同档补给|combat_50_3|1000/0/0|100.0%|24.91|25/28|0|2000|600000/110000/700000|
|50|同档补给|combat_50_4|1000/0/0|100.0%|32.40|32/36|0|2000|600000/110000/700000|
|50|同档补给|boss_50|0/1000/0|0.0%|22.91|22/26|180000|2000|0/0/0|
|65|阶段自给|combat_65_1|4/996/0|0.4%|22.46|22/24|179280|0|8800/880/7200|
|65|阶段自给|combat_65_2|0/1000/0|0.0%|21.43|21/23|180000|0|0/0/0|
|65|阶段自给|combat_65_3|3/997/0|0.3%|23.35|23/24|179460|0|6600/660/5400|
|65|阶段自给|combat_65_4|0/1000/0|0.0%|21.41|21/23|180000|0|0/0/0|
|65|阶段自给|boss_65|0/1000/0|0.0%|19.24|19/21|180000|0|0/0/0|
|65|同档补给|combat_65_1|1000/0/0|100.0%|26.20|26/31|0|2000|2200000/220000/1800000|
|65|同档补给|combat_65_2|1000/0/0|100.0%|28.98|29/33|0|2000|2200000/220000/1800000|
|65|同档补给|combat_65_3|1000/0/0|100.0%|26.97|27/32|0|2000|2200000/220000/1800000|
|65|同档补给|combat_65_4|1000/0/0|100.0%|30.07|30/34|0|2000|2200000/220000/1800000|
|65|同档补给|boss_65|0/1000/0|0.0%|27.89|27/32|180000|2000|0/0/0|
|80|阶段自给|combat_80_1|0/1000/0|0.0%|21.37|21/23|180000|0|0/0/0|
|80|阶段自给|combat_80_2|0/1000/0|0.0%|21.36|21/23|180000|0|0/0/0|
|80|阶段自给|combat_80_3|0/1000/0|0.0%|22.23|22/24|180000|0|0/0/0|
|80|阶段自给|combat_80_4|0/1000/0|0.0%|21.48|21/24|180000|0|0/0/0|
|80|阶段自给|boss_80|0/1000/0|0.0%|19.25|19/21|180000|0|0/0/0|
|80|同档补给|combat_80_1|1000/0/0|100.0%|27.70|27/34|0|2000|8000000/420000/4500000|
|80|同档补给|combat_80_2|1000/0/0|100.0%|30.87|31/35|0|2000|8000000/420000/4500000|
|80|同档补给|combat_80_3|1000/0/0|100.0%|28.01|28/33|0|2000|8000000/420000/4500000|
|80|同档补给|combat_80_4|1000/0/0|100.0%|28.89|28/35|0|2000|8000000/420000/4500000|
|80|同档补给|boss_80|13/987/0|1.3%|32.49|33/39|177660|2000|416000/16380/234000|

## 连续十胜路线

仅成功路线统计平均秒数；全部尝试的战败、撤退、复活等待和补给仍合计记录。

|档位|配置|完成/1000|成功路线平均秒|总战败/撤退|总复活等待秒|总耗补给|
|---|---|---:|---:|---|---:|---:|
|1|阶段自给|1000|96.59|0/0|0|0|
|1|同档补给|1000|96.59|0/0|0|11000|
|10|阶段自给|1000|1553.14|7360/0|1324800|0|
|10|同档补给|1000|136.21|0/0|0|11000|
|20|阶段自给|18|3364.61|18004/0|3240720|0|
|20|同档补给|1000|280.44|593/0|106740|12159|
|35|阶段自给|0|—|18649/0|3356820|0|
|35|同档补给|1000|332.92|546/0|98280|12058|
|50|阶段自给|0|—|18000/0|3240000|0|
|50|同档补给|1000|268.51|0/0|0|11000|
|65|阶段自给|0|—|18000/0|3240000|0|
|65|同档补给|1000|279.54|0/0|0|11000|
|80|阶段自给|0|—|18000/0|3240000|0|
|80|同档补给|1000|288.62|0/0|0|11000|

## 实际掉落汇总

每行对应1000次独立单场，包含失败零产出；不将掉落概率当成保证供货。

- 1/阶段自给/combat_1_1：`{"herb":265}`
- 1/阶段自给/combat_1_2：`{"ore_1":299}`
- 1/阶段自给/combat_1_3：`{"wood_1":302}`
- 1/阶段自给/combat_1_4：`{"beast_1":285}`
- 1/阶段自给/boss_1：`{"core":17,"herb_10":3}`
- 1/同档补给/combat_1_1：`{"herb":265}`
- 1/同档补给/combat_1_2：`{"ore_1":299}`
- 1/同档补给/combat_1_3：`{"wood_1":302}`
- 1/同档补给/combat_1_4：`{"beast_1":285}`
- 1/同档补给/boss_1：`{"core":501,"herb_10":58}`
- 10/阶段自给/combat_10_1：`{"book_passive_focus":6,"herb_10":328}`
- 10/阶段自给/combat_10_2：`{"book_passive_focus":1,"ore_10":83}`
- 10/阶段自给/combat_10_3：`{"book_passive_focus":6,"wood_10":271}`
- 10/阶段自给/combat_10_4：`{"beast_10":274,"book_passive_focus":4}`
- 10/阶段自给/boss_10：`{}`
- 10/同档补给/combat_10_1：`{"book_passive_focus":6,"herb_10":357}`
- 10/同档补给/combat_10_2：`{"book_passive_focus":3,"ore_10":365}`
- 10/同档补给/combat_10_3：`{"book_passive_focus":6,"wood_10":313}`
- 10/同档补给/combat_10_4：`{"beast_10":286,"book_passive_focus":5}`
- 10/同档补给/boss_10：`{}`
- 20/阶段自给/combat_20_1：`{"book_technique_arcane_20":2,"book_technique_bow_20":2,"book_technique_crossbow_20":1,"book_technique_earth_20":1,"book_technique_metal_20":2,"book_technique_wood_20":3,"ore_20":59}`
- 20/阶段自给/combat_20_2：`{"book_passive_agility":2,"book_technique_arcane_20":2,"book_technique_artifact_20":3,"book_technique_bow_20":2,"book_technique_crossbow_20":2,"book_technique_earth_20":2,"book_technique_fire_20":2,"book_technique_metal_20":4,"book_technique_saber_20":1,"book_technique_spear_20":3,"book_technique_sword_20":2,"book_technique_wood_20":4,"wood_20":221}`
- 20/阶段自给/combat_20_3：`{"beast_20":169,"book_passive_agility":1,"book_technique_bow_20":2,"book_technique_crossbow_20":1,"book_technique_earth_20":5,"book_technique_fire_20":2,"book_technique_metal_20":1,"book_technique_saber_20":1,"book_technique_spear_20":2,"book_technique_sword_20":1,"book_technique_water_20":4,"book_technique_wood_20":2}`
- 20/阶段自给/combat_20_4：`{}`
- 20/阶段自给/boss_20：`{}`
- 20/同档补给/combat_20_1：`{"book_passive_agility":3,"book_technique_arcane_20":4,"book_technique_artifact_20":1,"book_technique_bow_20":4,"book_technique_crossbow_20":4,"book_technique_earth_20":5,"book_technique_fire_20":4,"book_technique_metal_20":1,"book_technique_saber_20":6,"book_technique_sword_20":7,"book_technique_water_20":1,"book_technique_wood_20":3,"ore_20":363}`
- 20/同档补给/combat_20_2：`{"book_passive_agility":2,"book_technique_arcane_20":1,"book_technique_artifact_20":3,"book_technique_bow_20":8,"book_technique_crossbow_20":3,"book_technique_earth_20":5,"book_technique_fire_20":3,"book_technique_metal_20":2,"book_technique_saber_20":5,"book_technique_spear_20":5,"book_technique_sword_20":3,"book_technique_water_20":2,"book_technique_wood_20":2,"wood_20":287}`
- 20/同档补给/combat_20_3：`{"beast_20":290,"book_passive_agility":4,"book_technique_arcane_20":4,"book_technique_artifact_20":2,"book_technique_bow_20":2,"book_technique_crossbow_20":3,"book_technique_earth_20":3,"book_technique_fire_20":1,"book_technique_metal_20":1,"book_technique_saber_20":4,"book_technique_spear_20":2,"book_technique_sword_20":4,"book_technique_water_20":2,"book_technique_wood_20":3}`
- 20/同档补给/combat_20_4：`{"book_passive_agility":6,"book_technique_arcane_20":5,"book_technique_artifact_20":2,"book_technique_bow_20":1,"book_technique_crossbow_20":4,"book_technique_earth_20":5,"book_technique_saber_20":5,"book_technique_spear_20":3,"book_technique_sword_20":5,"book_technique_water_20":5,"book_technique_wood_20":4,"herb_20":281}`
- 20/同档补给/boss_20：`{}`
- 35/阶段自给/combat_35_1：`{"beast_35":11}`
- 35/阶段自给/combat_35_2：`{}`
- 35/阶段自给/combat_35_3：`{"book_passive_protection":1,"wood_35":15}`
- 35/阶段自给/combat_35_4：`{}`
- 35/阶段自给/boss_35：`{}`
- 35/同档补给/combat_35_1：`{"beast_35":345,"book_passive_protection":1}`
- 35/同档补给/combat_35_2：`{"ore_35":342}`
- 35/同档补给/combat_35_3：`{"book_passive_protection":7,"wood_35":274}`
- 35/同档补给/combat_35_4：`{"book_passive_protection":6,"herb_35":295}`
- 35/同档补给/boss_35：`{}`
- 50/阶段自给/combat_50_1：`{"book_technique_spear_50":1,"herb_50":10}`
- 50/阶段自给/combat_50_2：`{}`
- 50/阶段自给/combat_50_3：`{"beast_50":6}`
- 50/阶段自给/combat_50_4：`{}`
- 50/阶段自给/boss_50：`{}`
- 50/同档补给/combat_50_1：`{"book_passive_mana":1,"book_technique_arcane_50":3,"book_technique_artifact_50":1,"book_technique_bow_50":2,"book_technique_crossbow_50":1,"book_technique_earth_50":7,"book_technique_fire_50":4,"book_technique_metal_50":2,"book_technique_spear_50":3,"book_technique_water_50":1,"book_technique_wood_50":3,"herb_50":358}`
- 50/同档补给/combat_50_2：`{"book_passive_mana":5,"book_technique_arcane_50":2,"book_technique_artifact_50":2,"book_technique_bow_50":2,"book_technique_crossbow_50":2,"book_technique_earth_50":3,"book_technique_fire_50":4,"book_technique_metal_50":3,"book_technique_saber_50":2,"book_technique_spear_50":4,"book_technique_sword_50":4,"book_technique_water_50":2,"book_technique_wood_50":3,"ore_50":350}`
- 50/同档补给/combat_50_3：`{"beast_50":269,"book_passive_mana":3,"book_technique_arcane_50":3,"book_technique_artifact_50":3,"book_technique_bow_50":3,"book_technique_crossbow_50":6,"book_technique_earth_50":2,"book_technique_fire_50":5,"book_technique_metal_50":4,"book_technique_saber_50":5,"book_technique_spear_50":2,"book_technique_sword_50":5,"book_technique_water_50":3,"book_technique_wood_50":4}`
- 50/同档补给/combat_50_4：`{"book_passive_mana":5,"book_technique_arcane_50":4,"book_technique_bow_50":2,"book_technique_crossbow_50":5,"book_technique_earth_50":3,"book_technique_fire_50":1,"book_technique_metal_50":5,"book_technique_saber_50":1,"book_technique_spear_50":3,"book_technique_sword_50":3,"book_technique_water_50":4,"book_technique_wood_50":1,"wood_50":291}`
- 50/同档补给/boss_50：`{}`
- 65/阶段自给/combat_65_1：`{"herb_65":2}`
- 65/阶段自给/combat_65_2：`{}`
- 65/阶段自给/combat_65_3：`{"wood_65":2}`
- 65/阶段自给/combat_65_4：`{}`
- 65/阶段自给/boss_65：`{}`
- 65/同档补给/combat_65_1：`{"herb_65":349}`
- 65/同档补给/combat_65_2：`{"ore_65":321}`
- 65/同档补给/combat_65_3：`{"wood_65":277}`
- 65/同档补给/combat_65_4：`{"beast_65":291}`
- 65/同档补给/boss_65：`{}`
- 80/阶段自给/combat_80_1：`{}`
- 80/阶段自给/combat_80_2：`{}`
- 80/阶段自给/combat_80_3：`{}`
- 80/阶段自给/combat_80_4：`{}`
- 80/阶段自给/boss_80：`{}`
- 80/同档补给/combat_80_1：`{"book_technique_arcane_80":6,"book_technique_artifact_80":4,"book_technique_crossbow_80":6,"book_technique_earth_80":6,"book_technique_fire_80":2,"book_technique_metal_80":2,"book_technique_saber_80":1,"book_technique_spear_80":1,"book_technique_sword_80":2,"book_technique_water_80":6,"book_technique_wood_80":1,"herb_80":360}`
- 80/同档补给/combat_80_2：`{"book_technique_arcane_80":2,"book_technique_artifact_80":3,"book_technique_bow_80":5,"book_technique_crossbow_80":2,"book_technique_earth_80":5,"book_technique_fire_80":4,"book_technique_metal_80":6,"book_technique_saber_80":4,"book_technique_spear_80":4,"book_technique_sword_80":3,"book_technique_water_80":2,"book_technique_wood_80":2,"ore_80":350}`
- 80/同档补给/combat_80_3：`{"book_technique_arcane_80":3,"book_technique_artifact_80":2,"book_technique_bow_80":3,"book_technique_crossbow_80":4,"book_technique_earth_80":1,"book_technique_fire_80":3,"book_technique_metal_80":5,"book_technique_saber_80":6,"book_technique_spear_80":4,"book_technique_sword_80":3,"book_technique_water_80":1,"book_technique_wood_80":2,"wood_80":312}`
- 80/同档补给/combat_80_4：`{"beast_80":282,"book_technique_arcane_80":2,"book_technique_artifact_80":2,"book_technique_bow_80":7,"book_technique_crossbow_80":3,"book_technique_earth_80":3,"book_technique_fire_80":5,"book_technique_metal_80":3,"book_technique_saber_80":5,"book_technique_spear_80":1,"book_technique_sword_80":2,"book_technique_water_80":5,"book_technique_wood_80":3}`
- 80/同档补给/boss_80：`{"book_technique_artifact_80":1,"book_technique_spear_80":1,"book_technique_sword_80":1,"core":104,"soul":6}`

## 解释边界

此基线比较固定阶段的两套可达配置，不包含练级成本、稀有功法获取期望、市场价格、首领后吐纳、十二流派穷举或全生命周期经济。高档战败/低胜率首先表明本配置/阶段存在瓶颈；不能据此直接认定首领不可达。所有数值保持原目录，仅提供后续逐项调值的证据。
