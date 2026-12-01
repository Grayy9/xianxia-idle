package realm

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

const techniqueAcquisitionAttemptCap = 5000

type techniqueAcquisitionRoute struct {
	TechniqueID        string
	Level              int
	Passive            bool
	Found              bool
	BossReady          bool
	Attempts           int
	WinsToBook         int
	WinsToBoss         int
	Deaths             int
	RevivalSeconds     int64
	Supplies           int64
	SecondsToBook      int64
	SecondsToBoss      int64
	BattleSeconds      int64
	RestockBatches     int
	RestockItems       int64
	RestockSeconds     int64
	RestockStones      int64
	RestockFailure     string
	BranchXP           int64
	DimensionXP        int64
	BaseBossOutcome    string
	LearnedBossOutcome string
}

type techniqueAcquisitionRestock struct {
	Batches  int
	Produced int64
	Seconds  int64
	Stones   int64
}

func restockTechniqueAcquisitionSupplies(p *State, level int, floor, target int64) (techniqueAcquisitionRestock, error) {
	var result techniqueAcquisitionRestock
	for _, slot := range []string{"food", "talisman", "potion"} {
		itemID := fmt.Sprintf("%s_%d", slot, level)
		if slot == "potion" {
			itemID = fmt.Sprintf("herbal_potion_%d", level)
		}
		if p.Inventory[itemID] >= floor {
			continue
		}
		beforeCount := p.Inventory[itemID]
		beforeTime := p.Last
		beforeStones := p.Stones
		shortages := 0
		err := balanceEnsure(p, itemID, target, 0, &shortages)
		result.Batches++
		result.Produced += p.Inventory[itemID] - beforeCount
		result.Seconds += int64(p.Last.Sub(beforeTime) / time.Second)
		result.Stones += beforeStones - p.Stones
		if err != nil {
			return result, fmt.Errorf("restock %s: %w", itemID, err)
		}
	}
	return result, nil
}

func TestTechniqueAcquisitionUsesRealDropsAndLearningCommands(t *testing.T) {
	route := runTechniqueAcquisitionRoute(t, "technique_sword_20", "xiantu-acquisition-smoke-v1", techniqueAcquisitionAttemptCap)
	if !route.Found || !route.BossReady {
		t.Fatalf("fixed-seed route did not acquire the manual and unlock the boss: %+v", route)
	}
	if route.WinsToBook < 1 || route.WinsToBoss < 10 || route.BaseBossOutcome == "" || route.LearnedBossOutcome == "" {
		t.Fatalf("route omitted acquisition or paired boss results: %+v", route)
	}
}

func TestTechniqueAcquisitionCanRestockConsumablesFromRealProduction(t *testing.T) {
	p := balancePlayerForBranch(80, "fire", true, "xiantu-acquisition-restock-smoke-v1")
	itemID := "talisman_80"
	p.Inventory[itemID] = 4
	startedAt := p.Last

	restock, err := restockTechniqueAcquisitionSupplies(p, 80, 5, 20)
	if err != nil {
		t.Fatal("restock with the real self-supply route:", err)
	}
	if p.Inventory[itemID] < 20 || restock.Produced < 16 {
		t.Fatalf("restock did not refill talismans to the target: inventory=%d report=%+v", p.Inventory[itemID], restock)
	}
	if restock.Batches != 1 || restock.Seconds <= 0 || !p.Last.After(startedAt) {
		t.Fatalf("restock did not include a real production cost: %+v, elapsed=%s", restock, p.Last.Sub(startedAt))
	}
}

func TestSustainableTechniqueAcquisitionRouteRestocksAndFindsManual(t *testing.T) {
	route := runSustainableTechniqueAcquisitionRoute(t, "technique_sword_20", "combat_20_1", "xiantu-acquisition-sustainable-smoke-v1", techniqueAcquisitionAttemptCap)
	if !route.Found || !route.BossReady {
		t.Fatalf("sustainable fixed-seed route did not acquire the manual and unlock the boss: %+v", route)
	}
	if route.RestockBatches == 0 || route.RestockItems == 0 || route.RestockSeconds <= 0 {
		t.Fatalf("route did not account for real consumable restocking: %+v", route)
	}
}

func TestWriteTechniqueAcquisitionScreen(t *testing.T) {
	path := os.Getenv("XIANTU_TECHNIQUE_ACQUISITION_REPORT")
	if path == "" {
		t.Skip("set XIANTU_TECHNIQUE_ACQUISITION_REPORT to generate the fixed-seed acquisition screen")
	}
	const samples = 30
	targets := techniqueAcquisitionTargets()
	if len(targets) != 40 {
		t.Fatalf("expected 36 higher-level branch manuals and 4 passive manuals, got %d", len(targets))
	}

	results := make(map[string][]techniqueAcquisitionRoute, len(targets))
	for _, id := range targets {
		for seed := 0; seed < samples; seed++ {
			route := runTechniqueAcquisitionRoute(t, id, fmt.Sprintf("xiantu-technique-acquisition-v1/%s/%d", id, seed), techniqueAcquisitionAttemptCap)
			results[id] = append(results[id], route)
		}
		t.Logf("acquisition route %s complete", id)
	}

	var out strings.Builder
	fmt.Fprintln(&out, "# 《仙途》高阶秘籍真实获取筛查 · 2026-11-26")
	catalogJSON, _ := json.Marshal(Catalog)
	fmt.Fprintf(&out, "目录SHA256（Go序列化）：`%x`。目标秘籍 %d 种；每种 %d 个固定种子，共 %d 条获取路线；单条路线最多尝试 %d 场普通战。\n\n", sha256.Sum256(catalogJSON), len(targets), samples, len(targets)*samples, techniqueAcquisitionAttemptCap)
	fmt.Fprintln(&out, "每条路线从已达对应阶段门槛、已用真实制作准备同档武器/重甲/气血佩饰与20份灵膳、符箓、回灵露的角色开始；角色初始携带可制作的1级流派功法，稀有目标手册未预置，灵石准备预算100万。装备/补给准备时间不计入刷取时间，因而结果是阶段横截面，不是从新角色开始的总养成时间。")
	fmt.Fprintln(&out, "流派秘籍使用对应流派武器；被动秘籍使用剑修作为共同基础。目标手册从目录规定区域的第一只普通怪实战刷取，仅胜利结算掉落；战败后真实等待180秒并重试。取得手册后若区域普通胜场不足10场，则继续战斗满足首领门槛。随后通过真实学习/编组命令配置进阶角色，与取得手册时复制的基线状态对战同区首领；两者起始生命/灵力、补给、阶段成长和随机种子/抽数相同。")
	fmt.Fprintln(&out, "每种目标最多5000场普通战。取书胜场/耗时只汇总实际获书路线；总遭遇、死亡、复活、经验与补给覆盖全部种子，包括达到上限仍未完成的路线；首领准备时间与战斗比较只汇总取得手册且满足真实十胜门槛的路线。截尾数单独报告，避免只看成功者而低估困难。首领为单次配对筛查，仅用于发现差异，不表示统计显著或全局最优。")
	fmt.Fprintln(&out, "\n## 获取与准备成本\n\n|手册|级别|类型/流派|取书成功/种子|首领就绪/种子|未就绪/封顶|获书胜场平均/P50/P90（已获书）|获书后到首领额外胜场（已获书）|遭遇次数平均/P50/P90（全部种子）|死亡数平均/P50/P90（全部种子）|复活秒平均/P50/P90（全部种子）|获书分钟平均/P50/P90（已获书）|首领准备分钟平均/P50/P90（就绪）|经验增量（流派均值/P50/P90；属性均值/P50/P90）|补给物品数平均/P50/P90（全部种子）|")
	fmt.Fprintln(&out, "|---|---:|---|---:|---:|---:|---|---|---|---|---|---|---|---|---|")
	for _, id := range targets {
		technique := Catalog.Techniques[id]
		routes := results[id]
		ready := make([]techniqueAcquisitionRoute, 0, len(routes))
		var winsToBook, extraWins, attempts, deaths, revival, secondsToBook, secondsToBoss, branchXP, dimensionXP, supplies []int64
		baseWins, learnedWins, improved, worsened := 0, 0, 0, 0
		found := 0
		for _, route := range routes {
			attempts = append(attempts, int64(route.Attempts))
			deaths = append(deaths, int64(route.Deaths))
			revival = append(revival, route.RevivalSeconds)
			branchXP = append(branchXP, route.BranchXP)
			dimensionXP = append(dimensionXP, route.DimensionXP)
			supplies = append(supplies, route.Supplies)
			if route.Found {
				found++
				winsToBook = append(winsToBook, int64(route.WinsToBook))
				extraWins = append(extraWins, int64(route.WinsToBoss-route.WinsToBook))
				secondsToBook = append(secondsToBook, route.SecondsToBook)
			}
			if !route.BossReady {
				continue
			}
			ready = append(ready, route)
			secondsToBoss = append(secondsToBoss, route.SecondsToBoss)
			if route.BaseBossOutcome == "success" {
				baseWins++
			}
			if route.LearnedBossOutcome == "success" {
				learnedWins++
			}
			if route.BaseBossOutcome != "success" && route.LearnedBossOutcome == "success" {
				improved++
			}
			if route.BaseBossOutcome == "success" && route.LearnedBossOutcome != "success" {
				worsened++
			}
		}
		kind := "流派"
		branch := technique.Branch
		if technique.Passive {
			kind = "被动"
			branch = "all"
		}
		fmt.Fprintf(&out, "|`%s`|%d|%s/%s|%d/%d|%d/%d|%d|%s|%s|%s|%s|%s|%s|%s|流派 %s；属性 %s|%s|\n",
			id, technique.Level, kind, branch, found, len(routes), len(ready), len(routes), len(routes)-len(ready), acquisitionMetric(winsToBook), acquisitionMetric(extraWins), acquisitionMetric(attempts), acquisitionMetric(deaths), acquisitionMetric(revival), acquisitionMinutes(secondsToBook), acquisitionMinutes(secondsToBoss), acquisitionMetric(branchXP), acquisitionMetric(dimensionXP), acquisitionMetric(supplies))
	}
	fmt.Fprintln(&out, "\n## 首领配对结果\n\n|手册|首领就绪样本|未学习目标秘籍胜场|取得并学会后胜场|配对改善/退步|")
	fmt.Fprintln(&out, "|---|---:|---:|---:|---:|")
	for _, id := range targets {
		routes := results[id]
		ready, baseWins, learnedWins, improved, worsened := 0, 0, 0, 0, 0
		for _, route := range routes {
			if !route.BossReady {
				continue
			}
			ready++
			if route.BaseBossOutcome == "success" {
				baseWins++
			}
			if route.LearnedBossOutcome == "success" {
				learnedWins++
			}
			if route.BaseBossOutcome != "success" && route.LearnedBossOutcome == "success" {
				improved++
			}
			if route.BaseBossOutcome == "success" && route.LearnedBossOutcome != "success" {
				worsened++
			}
		}
		fmt.Fprintf(&out, "|`%s`|%d/30|%d|%d|%d/%d|\n", id, ready, baseWins, learnedWins, improved, worsened)
	}
	fmt.Fprintln(&out, "\n## 解释边界\n\n每种目标只用30条固定种子路线，且只测试目录中的第一只普通怪作为来源，不是最优刷取路径搜索；首领比较每条路线仅打一场。准备装备与阶段资格预置，未计练级、采集/制作时间和灵石的完整角色生命周期成本。结果只说明在本设置下实际掉落、学习和配对战斗如何表现，不据此调整掉率或战斗数值。")
	if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
		t.Fatal(err)
	}
}

func techniqueAcquisitionTargets() []string {
	targets := make([]string, 0, 40)
	for id, technique := range Catalog.Techniques {
		if technique.Passive || technique.Level == 20 || technique.Level == 50 || technique.Level == 80 {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)
	return targets
}

func runTechniqueAcquisitionRoute(t *testing.T, techniqueID, seed string, attemptCap int) techniqueAcquisitionRoute {
	return runTechniqueAcquisitionRouteWithRestock(t, techniqueID, "", seed, attemptCap, false)
}

func runSustainableTechniqueAcquisitionRoute(t *testing.T, techniqueID, enemyID, seed string, attemptCap int) techniqueAcquisitionRoute {
	return runTechniqueAcquisitionRouteWithRestock(t, techniqueID, enemyID, seed, attemptCap, true)
}

func runTechniqueAcquisitionRouteWithRestock(t *testing.T, techniqueID, enemyID, seed string, attemptCap int, restockSupplies bool) techniqueAcquisitionRoute {
	t.Helper()
	technique, ok := Catalog.Techniques[techniqueID]
	if !ok {
		t.Fatalf("unknown technique %s", techniqueID)
	}
	stage := 0
	for _, level := range balanceLevels {
		if level <= technique.Level {
			stage = level
		}
	}
	if stage == 0 {
		t.Fatalf("technique %s has no matching region", techniqueID)
	}
	branch := technique.Branch
	if technique.Passive {
		branch = "sword"
	}
	p := balancePlayerForBranch(stage, branch, true, seed)
	manualID := "book_" + techniqueID
	if p.Inventory[manualID] > 0 {
		t.Fatalf("target manual %s was preloaded", manualID)
	}
	zoneID := fmt.Sprintf("zone_%d", stage)
	if enemyID == "" {
		enemyID = fmt.Sprintf("combat_%d_1", stage)
	}
	bossID := fmt.Sprintf("boss_%d", stage)
	dimension := technique.Requirement
	if dimension == "body" {
		dimension = "physique"
	} else if dimension == "spirit" || dimension == "" {
		dimension = "mind"
	}
	start := p.Last
	startBranchXP := number(p.Branches[branch].XP)
	startDimensionXP := number(p.Dimensions[dimension].XP)
	route := techniqueAcquisitionRoute{TechniqueID: techniqueID, Level: stage, Passive: technique.Passive}
	for attempt := 0; attempt < attemptCap; attempt++ {
		route.Attempts = attempt + 1
		if route.Found && p.WinProgress[zoneID] >= 10 {
			break
		}
		fight := balanceEncounter(p, enemyID)
		route.BattleSeconds += fight.Seconds
		route.Supplies += fight.Supplies
		switch fight.Outcome {
		case "success":
			route.WinsToBoss++
		case "defeat":
			route.Deaths++
			route.RevivalSeconds += fight.RevivalSeconds
		case "retreat":
		default:
			t.Fatalf("unexpected acquisition outcome %q for %s", fight.Outcome, techniqueID)
		}
		if !route.Found && p.Inventory[manualID] > 0 {
			route.Found = true
			route.WinsToBook = route.WinsToBoss
			route.SecondsToBook = int64(p.Last.Sub(start) / time.Second)
		}
		if fight.RevivalSeconds > 0 {
			Advance(p, p.Last.Add(time.Duration(fight.RevivalSeconds)*time.Second))
			if p.Current != nil {
				if err := Command(p, Cmd{Type: "stop"}, p.Last); err != nil {
					t.Fatalf("stop after revival for %s: %v", techniqueID, err)
				}
			}
		}
		if restockSupplies {
			if route.Found && p.WinProgress[zoneID] >= 10 {
				break
			}
			restock, err := restockTechniqueAcquisitionSupplies(p, stage, 5, 20)
			route.RestockBatches += restock.Batches
			route.RestockItems += restock.Produced
			route.RestockSeconds += restock.Seconds
			route.RestockStones += restock.Stones
			if err != nil {
				route.RestockFailure = err.Error()
				break
			}
		}
	}
	route.WinsToBoss = p.WinProgress[zoneID]
	route.BossReady = route.Found && route.WinsToBoss >= 10
	route.SecondsToBoss = int64(p.Last.Sub(start) / time.Second)
	branchXP := number(p.Branches[branch].XP)
	route.BranchXP = new(big.Int).Sub(branchXP, startBranchXP).Int64()
	dimensionXP := number(p.Dimensions[dimension].XP)
	route.DimensionXP = new(big.Int).Sub(dimensionXP, startDimensionXP).Int64()
	route.Deaths = p.Deaths
	if route.BossReady {
		baseline := Clone(p)
		learned := Clone(p)
		if err := Command(learned, Cmd{Type: "learn", ItemID: techniqueID}, learned.Last); err != nil {
			t.Fatalf("learn acquired manual %s: %v", techniqueID, err)
		}
		if technique.Passive {
			if err := Command(learned, Cmd{Type: "passives", IDs: []string{techniqueID}}, learned.Last); err != nil {
				t.Fatalf("equip acquired passive %s: %v", techniqueID, err)
			}
		} else {
			loadout := append(append([]string{}, learned.Loadout...), techniqueID)
			if err := Command(learned, Cmd{Type: "loadout", IDs: loadout}, learned.Last); err != nil {
				t.Fatalf("equip acquired technique %s: %v", techniqueID, err)
			}
		}
		route.BaseBossOutcome = balanceEncounter(baseline, bossID).Outcome
		route.LearnedBossOutcome = balanceEncounter(learned, bossID).Outcome
	}
	return route
}

func acquisitionMetric(values []int64) string {
	if len(values) == 0 {
		return "—"
	}
	ordered := append([]int64{}, values...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
	var sum int64
	for _, value := range ordered {
		sum += value
	}
	mean := float64(sum) / float64(len(ordered))
	return fmt.Sprintf("%.1f/%d/%d", mean, ordered[(len(ordered)-1)*50/100], ordered[(len(ordered)-1)*90/100])
}

func acquisitionMinutes(values []int64) string {
	if len(values) == 0 {
		return "—"
	}
	ordered := append([]int64{}, values...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
	var sum int64
	for _, value := range ordered {
		sum += value
	}
	meanMinutes := float64(sum) / float64(len(ordered)) / 60
	p50 := float64(ordered[(len(ordered)-1)*50/100]) / 60
	p90 := float64(ordered[(len(ordered)-1)*90/100]) / 60
	return fmt.Sprintf("%.1f/%.1f/%.1f", meanMinutes, p50, p90)
}
