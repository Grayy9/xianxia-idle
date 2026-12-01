package realm

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestBalanceFixturesAndReproducibility(t *testing.T) {
	for _, level := range []int{1, 10, 20, 35, 50, 65, 80} {
		for _, branch := range branchIDs {
			for _, optimized := range []bool{false, true} {
				p := balancePlayerForBranch(level, branch, optimized, "fixture/"+branch)
				if p.Branch != branch {
					t.Fatalf("branch fixture %s produced %s", branch, p.Branch)
				}
				if p.Dimensions["physique"].Level != level {
					t.Fatal("inconsistent XP fixture")
				}
				for _, g := range p.Equipment {
					if Catalog.Items[g.ItemID].Level > level {
						t.Fatal("future equipment", g)
					}
				}
				for id, n := range p.Inventory {
					if n > 0 && Catalog.Items[id].Level > level {
						t.Fatal("future supply", id)
					}
				}
				for _, id := range p.KnownTechniques {
					if Catalog.Techniques[id].Level > level {
						t.Fatal("future technique", id)
					}
				}
				if len(p.Loadout) != 1 || Catalog.Techniques[p.Loadout[0]].Branch != branch {
					t.Fatalf("branch fixture %s has invalid loadout: %v", branch, p.Loadout)
				}
			}
		}
	}
	a := balanceEncounter(balancePlayer(20, true, "repeatable"), "combat_20_1")
	b := balanceEncounter(balancePlayer(20, true, "repeatable"), "combat_20_1")
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("non deterministic encounters: %+v / %+v", a, b)
	}
	if a.Seconds <= 0 || a.Outcome == "" {
		t.Fatalf("empty encounter: %+v", a)
	}
	for _, level := range []int{1, 10, 20, 35, 50, 65, 80} {
		a, err := balanceProduction(level, "production")
		if err != nil {
			t.Fatal(err)
		}
		b, err := balanceProduction(level, "production")
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("non deterministic production", level, err)
		}
		if a.Seconds <= 0 || a.Produced != 1 || a.Stones >= 0 {
			t.Fatalf("invalid production: %+v", a)
		}
	}
}

func TestEveryBranchHasARealStageCombatFixture(t *testing.T) {
	for _, level := range balanceLevels {
		for _, branch := range branchIDs {
			t.Run(fmt.Sprintf("%s/%d", branch, level), func(t *testing.T) {
				p := balancePlayer(level, true, fmt.Sprintf("branch-fixture/%s/%d", branch, level))
				if err := Command(p, Cmd{Type: "unequip", Slot: "weapon"}, p.Last); err != nil {
					t.Fatal("unequip starting weapon:", err)
				}

				weaponID := fmt.Sprintf("weapon_%s_%d", branch, level)
				shortages := 0
				if err := balanceEnsure(p, weaponID, 1, 0, &shortages); err != nil {
					t.Fatal("craft branch weapon:", err)
				}
				var weapon *Equipment
				for i := range p.Equipment {
					if p.Equipment[i].ItemID == weaponID {
						weapon = &p.Equipment[i]
					}
				}
				if weapon == nil {
					t.Fatalf("crafted weapon %s was not added to inventory", weaponID)
				}
				if err := Command(p, Cmd{Type: "equip", TargetID: weapon.ID}, p.Last); err != nil {
					t.Fatal("equip branch weapon:", err)
				}

				techniqueID := "technique_" + branch + "_1"
				manualID := "book_" + techniqueID
				if err := balanceEnsure(p, manualID, 1, 0, &shortages); err != nil {
					t.Fatal("craft branch manual:", err)
				}
				if !has(p.KnownTechniques, techniqueID) {
					if err := Command(p, Cmd{Type: "learn", ItemID: techniqueID}, p.Last); err != nil {
						t.Fatal("learn branch technique:", err)
					}
				}
				if err := Command(p, Cmd{Type: "loadout", IDs: []string{techniqueID}}, p.Last); err != nil {
					t.Fatal("load branch technique:", err)
				}
				if p.Branch != branch || Catalog.Items[weaponID].Branch != branch || len(p.Loadout) != 1 || Catalog.Techniques[p.Loadout[0]].Branch != branch {
					t.Fatalf("branch fixture mismatch: branch=%s weapon=%s loadout=%v", p.Branch, weaponID, p.Loadout)
				}
			})
		}
	}
}

var balanceEpoch = time.Unix(1700000000, 0).UTC()
var balanceLevels = []int{1, 10, 20, 35, 50, 65, 80}

// Preparation runs the real gather/craft clock. The starting stone budget is
// explicit; it is neither a simulated market nor an estimate of lifetime costs.
func balanceTracks(p *State, level int) {
	for _, tracks := range []map[string]Track{p.Skills, p.Dimensions, p.Branches} {
		for id := range tracks {
			tracks[id] = Progress(thresholds[level-1])
		}
	}
}

func balanceStock(p *State, id string) int64 {
	n := p.Inventory[id]
	for _, g := range p.Equipment {
		if g.ItemID == id {
			n++
		}
	}
	return n
}

func balanceRun(p *State, id string) error {
	if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
		return err
	}
	if p.Current == nil {
		return fmt.Errorf("%s did not start", id)
	}
	Advance(p, p.Last.Add(time.Duration(p.Current.RemainingMS)*time.Millisecond))
	if p.Current != nil {
		return fmt.Errorf("%s did not finish", id)
	}
	return nil
}

func balanceEnsure(p *State, id string, count int64, depth int, shortages *int) error {
	if depth > 16 {
		return fmt.Errorf("cyclic supply chain: %s", id)
	}
	var sourceID string
	for _, a := range Catalog.Actions {
		if a.Output == id && (a.Kind == "gather" || a.Kind == "craft") {
			sourceID = a.ID
			break
		}
	}
	if sourceID == "" {
		for _, a := range Catalog.Actions {
			if a.BonusItem == id && a.Kind == "gather" {
				sourceID = a.ID
				break
			}
		}
	}
	if sourceID == "" {
		return fmt.Errorf("no self-supply route for %s", id)
	}
	a := actions[sourceID]
	for attempts := 0; balanceStock(p, id) < count; attempts++ {
		if attempts > 1000 {
			return fmt.Errorf("supply attempt cap: %s", id)
		}
		*shortages++
		ids := make([]string, 0, len(a.Inputs))
		for input := range a.Inputs {
			ids = append(ids, input)
		}
		sort.Strings(ids)
		for _, input := range ids {
			if err := balanceEnsure(p, input, a.Inputs[input], depth+1, shortages); err != nil {
				return err
			}
		}
		if err := balanceRun(p, sourceID); err != nil {
			return fmt.Errorf("%s: %w", sourceID, err)
		}
	}
	return nil
}

func balancePlayer(level int, optimized bool, seed string) *State {
	return balancePlayerForBranch(level, "sword", optimized, seed)
}

func balancePlayerForBranch(level int, branch string, optimized bool, seed string) *State {
	p := New("基线角色", seed, balanceEpoch)
	balanceTracks(p, level)
	p.Stones = 1000000
	gearLevel := level
	if !optimized {
		for i, l := range balanceLevels {
			if l == level && i > 0 {
				gearLevel = balanceLevels[i-1]
			}
		}
	}
	shortages := 0
	for _, prefix := range []string{fmt.Sprintf("weapon_%s_", branch), "armor_heavy_", "charm_hp_"} {
		id := fmt.Sprintf("%s%d", prefix, gearLevel)
		if err := balanceEnsure(p, id, 1, 0, &shortages); err != nil {
			panic(err)
		}
		for _, g := range p.Equipment {
			if g.ItemID == id {
				if err := Command(p, Cmd{Type: "equip", TargetID: g.ID, Element: "wood"}, p.Last); err != nil {
					panic(err)
				}
				break
			}
		}
	}
	techniqueID := "technique_" + branch + "_1"
	if err := balanceEnsure(p, "book_"+techniqueID, 1, 0, &shortages); err != nil {
		panic(err)
	}
	if err := Command(p, Cmd{Type: "learn", ItemID: techniqueID}, p.Last); err != nil {
		panic(err)
	}
	if err := Command(p, Cmd{Type: "loadout", IDs: []string{techniqueID}}, p.Last); err != nil {
		panic(err)
	}
	if optimized {
		for _, slot := range []string{"food", "talisman", "potion"} {
			id := fmt.Sprintf("%s_%d", slot, level)
			if slot == "potion" {
				id = fmt.Sprintf("herbal_potion_%d", level)
			}
			if err := balanceEnsure(p, id, 20, 0, &shortages); err != nil {
				panic(err)
			}
			if err := Command(p, Cmd{Type: "consumable", Slot: slot, ItemID: id}, p.Last); err != nil {
				panic(err)
			}
		}
	}
	// Fix all XP tracks at the stage threshold after preparation. Equipment and
	// supplies remain actual outputs; mastery never affects combat duration.
	balanceTracks(p, level)
	Refresh(p)
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	p.RoundResults = nil
	p.Events = nil
	p.Rolls = 0
	p.Seed = seed
	return p
}

type balanceFight struct {
	Outcome                           string
	Seconds, RevivalSeconds, Supplies int64
	Stones, Cultivation               int64
	XP                                string
	Drops                             map[string]int64
}

// Stop on the first authoritative encounter result, before a death auto-retry.
func balanceEncounter(p *State, id string) balanceFight {
	start := p.Last
	before := captureReward(p)
	stock := int64(0)
	for _, slot := range []string{"food", "talisman", "potion"} {
		stock += p.Inventory[p.Consumables[slot]]
	}
	p.RoundResults = nil
	if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
		panic(err)
	}
	for ticks := 0; len(p.RoundResults) == 0; ticks++ {
		if ticks > 125 || p.Current == nil {
			panic("encounter did not terminate")
		}
		Advance(p, p.Last.Add(time.Duration(p.Current.RemainingMS)*time.Millisecond))
	}
	r := p.RoundResults[0]
	f := balanceFight{Outcome: r.Outcome, Seconds: int64(p.Last.Sub(start) / time.Second), Stones: p.Stones - before.stones, Cultivation: p.Cultivation - before.cultivation, XP: r.XP["combat"], Drops: r.Items}
	for _, slot := range []string{"food", "talisman", "potion"} {
		stock -= p.Inventory[p.Consumables[slot]]
	}
	f.Supplies = stock
	if r.Outcome == "defeat" {
		f.RevivalSeconds = 180
	}
	return f
}

type balanceProductionResult struct {
	Level                 int
	Seconds, Stones       int64
	Produced, Shortages   int
	XP, Inventory, Rounds string
}

func balanceProduction(level int, seed string) (balanceProductionResult, error) {
	p := New("生产基线", seed, balanceEpoch)
	balanceTracks(p, level)
	p.Stones = 1000000
	r := balanceProductionResult{Level: level}
	// Force the ingot route so gathering, intermediate processing, equipment,
	// wood, beast and herb supplies all participate at every tier.
	for _, id := range []string{fmt.Sprintf("ingot_%d", level), fmt.Sprintf("wood_%d", level)} {
		n := int64(3)
		if strings.HasPrefix(id, "wood_") {
			n = 1
		}
		if err := balanceEnsure(p, id, n, 0, &r.Shortages); err != nil {
			return r, err
		}
	}
	if err := balanceRun(p, fmt.Sprintf("mine_weapon_sword_%d", level)); err != nil {
		return r, err
	}
	for _, id := range []string{fmt.Sprintf("timber_board_%d", level), fmt.Sprintf("beast_cloth_%d", level), fmt.Sprintf("food_%d", level), fmt.Sprintf("talisman_%d", level), fmt.Sprintf("herbal_potion_%d", level)} {
		if err := balanceEnsure(p, id, 2, 0, &r.Shortages); err != nil {
			return r, err
		}
	}
	r.Seconds = int64(p.Last.Sub(balanceEpoch) / time.Second)
	r.Stones = p.Stones - 1000000
	r.Produced = len(p.Equipment)
	xp := map[string]string{}
	for id, tr := range p.Skills {
		v := number(tr.XP)
		v.Sub(v, number(thresholds[level-1]))
		if v.Sign() > 0 {
			xp[id] = v.String()
		}
	}
	b, _ := json.Marshal(xp)
	r.XP = string(b)
	b, _ = json.Marshal(p.Inventory)
	r.Inventory = string(b)
	b, _ = json.Marshal(p.Completed)
	r.Rounds = string(b)
	return r, nil
}

type balanceAggregate struct {
	Wins, Defeats, Retreats                      int
	Seconds, Wait, Supplies, Stones, Cultivation int64
	Drops                                        map[string]int64
	XP                                           string
	Durations                                    []int64
}

func (a *balanceAggregate) add(f balanceFight) {
	switch f.Outcome {
	case "success":
		a.Wins++
	case "defeat":
		a.Defeats++
	case "retreat":
		a.Retreats++
	}
	a.Seconds += f.Seconds
	a.Wait += f.RevivalSeconds
	a.Supplies += f.Supplies
	a.Stones += f.Stones
	a.Cultivation += f.Cultivation
	xp := number(a.XP)
	xp.Add(xp, number(f.XP))
	a.XP = xp.String()
	a.Durations = append(a.Durations, f.Seconds)
	if a.Drops == nil {
		a.Drops = map[string]int64{}
	}
	for id, n := range f.Drops {
		a.Drops[id] += n
	}
}

func (a *balanceAggregate) percentile(percent int) int64 {
	sort.Slice(a.Durations, func(i, j int) bool { return a.Durations[i] < a.Durations[j] })
	return a.Durations[(len(a.Durations)-1)*percent/100]
}

func TestWriteBalanceBaseline(t *testing.T) {
	path := os.Getenv("XIANTU_BALANCE_REPORT")
	if path == "" {
		t.Skip("set XIANTU_BALANCE_REPORT to generate the 1000-seed baseline")
	}
	const samples = 1000
	var out strings.Builder
	fmt.Fprintln(&out, "# 《仙途》固定种子基线 · 2026-11-21")
	catalogJSON, _ := json.Marshal(Catalog)
	fmt.Fprintf(&out, "目录SHA256（Go序列化）：`%x`。物品 %d / 行动 %d / 怪物 %d / 功法 %d。\n\n", sha256.Sum256(catalogJSON), len(Catalog.Items), len(Catalog.Actions), len(Catalog.Monsters), len(Catalog.Techniques))
	fmt.Fprintln(&out, "使用真实 realm.Command / Advance；时间步进到下一服务端事件，不复制战斗公式。七档四维、流派与技艺统一设为对应档位累计经验阈值；不代表从一级练到该档位的时间。阶段自给配上档剑/重甲/气血佩饰（1档用本档）；同档补给配本档三件与20份本档灵膳、符箓、回灵露。所有装备与补给通过真实采集/制作取得，起始灵石预算1000000，准备成本另列；不假设市场供货。均仅学习可抄录的青锋式，无祭炼或稀有秘籍，不声称全局最优。")
	fmt.Fprintln(&out, "每档/每套配置/每只普通怪与首领各1000固定种子；种子 xiantu-balance-v1/档位/样本/怪物ID，两套共享种子。单场准备前按未启用灵膳的上限满血满蓝；灵膳在开场提高上限，当前血量按实际引擎保留；首领独立测试预置该区十胜门槛，只报告条件胜率。失败记录强制180秒复活成本，单场不重试。另按四怪轮换实跑十胜路线，每种子最多40次尝试或3600秒；保留血蓝、成长、补给和战败重试，超界记未完成，不换算虚构的十胜时间。")
	fmt.Fprintln(&out, "## 七档生产\n\n每档种子 xiantu-production-v1/档位；目标：灵锭路线剑1件、板材/绒布/灵膳/符箓/回灵露各至少2份。递归补足真实缺料；随机多产与周期副产保留。缺料补采次数表示准备需求，非程序失败。经验是相对初始档位阈值的净增量。\n\n|档位|秒数|灵石净变|武器件数|缺料补采/加工次数|技艺经验净增|\n|---|---:|---:|---:|---:|---|")
	var productionDetails strings.Builder
	for _, level := range balanceLevels {
		r, err := balanceProduction(level, fmt.Sprintf("xiantu-production-v1/%d", level))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "|%d|%d|%d|%d|%d|`%s`|\n", level, r.Seconds, r.Stones, r.Produced, r.Shortages, r.XP)
		fmt.Fprintf(&productionDetails, "\n<details><summary>%d档真实轮数与剩余库存</summary>\n\n轮数：`%s`\n\n库存：`%s`\n\n</details>\n\n", level, r.Rounds, r.Inventory)
	}
	fmt.Fprint(&out, productionDetails.String())
	fmt.Fprintln(&out, "## 战斗准备\n\n准备使用独立固定种子 xiantu-prepare-v1/档位；制作后将经验固定回该档位，防止准备阶段经验混入战斗比较。所有成品无未来地区材料。\n\n|档位|配置|准备秒数|灵石消耗|气血/灵力|\n|---|---|---:|---:|---|")
	templates := map[string]*State{}
	for _, level := range balanceLevels {
		for _, optimized := range []bool{false, true} {
			label := "阶段自给"
			if optimized {
				label = "同档补给"
			}
			key := fmt.Sprintf("%d/%s", level, label)
			p := balancePlayer(level, optimized, fmt.Sprintf("xiantu-prepare-v1/%d", level))
			templates[key] = p
			fmt.Fprintf(&out, "|%d|%s|%d|%d|%d/%d|\n", level, label, int64(p.Last.Sub(balanceEpoch)/time.Second), 1000000-p.Stones, p.MaxHP, p.MaxMP)
		}
	}
	fmt.Fprintln(&out, "\n## 独立单场\n\n伤亡等待为所有样本强制等待合计；耗补给为实际消耗物品份数（灵膳一份可续10场）；奖励为全部样本累计。\n\n|档位|配置|敌人ID|胜/败/撤退|胜率|平均秒|P50/P95秒|复活等待秒|耗补给|灵石/修为/历练XP|\n|---|---|---|---|---:|---:|---|---:|---:|---|")
	var drops strings.Builder
	for _, level := range balanceLevels {
		for _, label := range []string{"阶段自给", "同档补给"} {
			base := templates[fmt.Sprintf("%d/%s", level, label)]
			for enemy := 1; enemy <= 5; enemy++ {
				id := fmt.Sprintf("combat_%d_%d", level, enemy)
				if enemy == 5 {
					id = fmt.Sprintf("boss_%d", level)
				}
				var a balanceAggregate
				for seed := 0; seed < samples; seed++ {
					p := Clone(base)
					p.Seed = fmt.Sprintf("xiantu-balance-v1/%d/%d/%s", level, seed, id)
					p.Rolls = 0
					p.WinProgress[fmt.Sprintf("zone_%d", level)] = 10
					a.add(balanceEncounter(p, id))
				}
				fmt.Fprintf(&out, "|%d|%s|%s|%d/%d/%d|%.1f%%|%.2f|%d/%d|%d|%d|%d/%d/%s|\n", level, label, id, a.Wins, a.Defeats, a.Retreats, float64(a.Wins)*100/samples, float64(a.Seconds)/samples, a.percentile(50), a.percentile(95), a.Wait, a.Supplies, a.Stones, a.Cultivation, a.XP)
				b, _ := json.Marshal(a.Drops)
				fmt.Fprintf(&drops, "- %d/%s/%s：`%s`\n", level, label, id, b)
			}
			t.Logf("single encounters %d %s complete", level, label)
		}
	}
	fmt.Fprintln(&out, "\n## 连续十胜路线\n\n仅成功路线统计平均秒数；全部尝试的战败、撤退、复活等待和补给仍合计记录。\n\n|档位|配置|完成/1000|成功路线平均秒|总战败/撤退|总复活等待秒|总耗补给|\n|---|---|---:|---:|---|---:|---:|")
	for _, level := range balanceLevels {
		for _, label := range []string{"阶段自给", "同档补给"} {
			complete := 0
			var successSeconds, wait, supplies int64
			deaths, retreats := 0, 0
			for seed := 0; seed < samples; seed++ {
				p := Clone(templates[fmt.Sprintf("%d/%s", level, label)])
				p.Seed = fmt.Sprintf("xiantu-route-v1/%d/%d", level, seed)
				p.Rolls = 0
				start := p.Last
				wins := 0
				for attempt := 0; attempt < 40 && p.Last.Sub(start) < time.Hour && wins < 10; attempt++ {
					f := balanceEncounter(p, fmt.Sprintf("combat_%d_%d", level, attempt%4+1))
					supplies += f.Supplies
					if f.Outcome == "success" {
						wins++
					}
					if f.Outcome == "retreat" {
						retreats++
					}
					if f.Outcome == "defeat" {
						deaths++
						wait += 180
						Advance(p, p.Last.Add(180*time.Second))
						// Revival has finished; stopping here prevents retrying the old
						// monster when moving to the next encounter in the route.
						if err := Command(p, Cmd{Type: "stop"}, p.Last); err != nil {
							t.Fatal(err)
						}
					}
				}
				if wins == 10 && p.Last.Sub(start) <= time.Hour {
					complete++
					successSeconds += int64(p.Last.Sub(start) / time.Second)
				}
			}
			avg := "—"
			if complete > 0 {
				avg = fmt.Sprintf("%.2f", float64(successSeconds)/float64(complete))
			}
			fmt.Fprintf(&out, "|%d|%s|%d|%s|%d/%d|%d|%d|\n", level, label, complete, avg, deaths, retreats, wait, supplies)
			t.Logf("ten-win route %d %s complete", level, label)
		}
	}
	fmt.Fprintf(&out, "\n## 实际掉落汇总\n\n每行对应1000次独立单场，包含失败零产出；不将掉落概率当成保证供货。\n\n%s", drops.String())
	fmt.Fprintln(&out, "\n## 解释边界\n\n此基线比较固定阶段的两套可达配置，不包含练级成本、稀有功法获取期望、市场价格、首领后吐纳、十二流派穷举或全生命周期经济。高档战败/低胜率首先表明本配置/阶段存在瓶颈；不能据此直接认定首领不可达。所有数值保持原目录，仅提供后续逐项调值的证据。")
	if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestWriteBranchBalanceScreen(t *testing.T) {
	path := os.Getenv("XIANTU_BRANCH_BALANCE_REPORT")
	if path == "" {
		t.Skip("set XIANTU_BRANCH_BALANCE_REPORT to generate the branch balance screen")
	}
	const samples = 100
	var out strings.Builder
	fmt.Fprintln(&out, "# 《仙途》十二流派战斗筛查 · 2026-11-26")
	catalogJSON, _ := json.Marshal(Catalog)
	fmt.Fprintf(&out, "目录SHA256（Go序列化）：`%x`。流派 %d / 阶段 %d / 物品 %d / 怪物 %d / 功法 %d。\n\n", sha256.Sum256(catalogJSON), len(branchIDs), len(balanceLevels), len(Catalog.Items), len(Catalog.Monsters), len(Catalog.Techniques))
	fmt.Fprintln(&out, "使用真实 `Command` / `Advance` 准备和战斗，不复制引擎公式。覆盖12流派、1/10/20/35/50/65/80档、阶段自给与同档补给两种装备负载：流派专属武器和可制作的1级对应功法；共用重甲、气血佩饰。无被动、祭炼或高阶/稀有秘籍。非1级档位角色轨道经验直接设为该档阈值，表示阶段横截面而非练级时间；装备、灵膳/符箓/回灵露通过真实制作获得，灵石准备预算100万，未引入市场。")
	fmt.Fprintln(&out, "每个配置对本区4种普通怪各跑100个配对固定随机种子（合计400场），首领跑100个种子；相同场景跨流派及配置共用种子。首领条件测试预置十场普通胜利，只比较条件战斗结果。战斗时间和强制180秒复活等待分列。样本用于筛查明显差异，不代表最优配装、秘籍掉落期望或完整数值平衡。")
	fmt.Fprintln(&out, "\n## 配置准备\n\n|档位|流派|配置|武器|功法|准备秒数|灵石消耗|气血/灵力|\n|---:|---|---|---|---|---:|---:|---:|")
	templates := map[string]*State{}
	for _, level := range balanceLevels {
		for _, branch := range branchIDs {
			for _, optimized := range []bool{false, true} {
				label := "阶段自给"
				if optimized {
					label = "同档补给"
				}
				key := fmt.Sprintf("%d/%s/%s", level, branch, label)
				p := balancePlayerForBranch(level, branch, optimized, "xiantu-branch-prepare-v1/"+key)
				templates[key] = p
				gearLevel := level
				if !optimized {
					for i, candidate := range balanceLevels {
						if candidate == level && i > 0 {
							gearLevel = balanceLevels[i-1]
						}
					}
				}
				fmt.Fprintf(&out, "|%d|%s|%s|`weapon_%s_%d`|`technique_%s_1`|%d|%d|%d/%d|\n", level, branch, label, branch, gearLevel, branch, int64(p.Last.Sub(balanceEpoch)/time.Second), 1000000-p.Stones, p.MaxHP, p.MaxMP)
			}
		}
	}
	fmt.Fprintln(&out, "\n## 固定种子单场筛查\n\n平均耗时只含战斗回合；掉落和首领首胜奖励未合并到本表。补给为所有样本的实际消耗份数。\n\n|档位|流派|配置|场景|样本数|胜/败/撤退|胜率|平均秒|P50/P95秒|复活等待秒|补给份数|灵石/修为/历练XP|\n|---:|---|---|---|---:|---|---:|---:|---|---:|---:|---:|")
	for _, level := range balanceLevels {
		for _, branch := range branchIDs {
			for _, optimized := range []bool{false, true} {
				label := "阶段自给"
				if optimized {
					label = "同档补给"
				}
				base := templates[fmt.Sprintf("%d/%s/%s", level, branch, label)]
				for scenario := 0; scenario < 2; scenario++ {
					var a balanceAggregate
					count := samples
					name := "首领条件战"
					if scenario == 0 {
						count *= 4
						name = "普通战四怪轮换"
					}
					for enemy := 1; enemy <= 4; enemy++ {
						if scenario == 1 && enemy > 1 {
							break
						}
						id := fmt.Sprintf("combat_%d_%d", level, enemy)
						if scenario == 1 {
							id = fmt.Sprintf("boss_%d", level)
						}
						for seed := 0; seed < samples; seed++ {
							p := Clone(base)
							p.Seed = fmt.Sprintf("xiantu-branch-screen-v1/%d/%d/%s", level, seed, id)
							p.Rolls = 0
							p.WinProgress[fmt.Sprintf("zone_%d", level)] = 10
							a.add(balanceEncounter(p, id))
						}
					}
					fmt.Fprintf(&out, "|%d|%s|%s|%s|%d|%d/%d/%d|%.1f%%|%.2f|%d/%d|%d|%d|%d/%d/%s|\n", level, branch, label, name, count, a.Wins, a.Defeats, a.Retreats, float64(a.Wins)*100/float64(count), float64(a.Seconds)/float64(count), a.percentile(50), a.percentile(95), a.Wait, a.Supplies, a.Stones, a.Cultivation, a.XP)
				}
			}
		}
	}
	fmt.Fprintln(&out, "\n## 边界\n\n此筛查不跑连续十胜路线，不模拟高阶秘籍/被动学习、祭炼、首领掉落后再战、吐纳、成长经验反馈或玩家市场，因而不能单独支撑数值改动。原剑修千种子全基线保留在 `xiantu-balance-baseline-2026-11.md`。")
	if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
		t.Fatal(err)
	}
}
