package realm

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBossTechniqueRouteWaitsForTenOrdinaryWinsBeforeSwitching(t *testing.T) {
	tests := []struct {
		name         string
		ordinaryWins int
		found        bool
		wantTarget   string
	}{
		{name: "ordinary fight before threshold", ordinaryWins: 9, wantTarget: "combat_80_2"},
		{name: "keep ordinary fights until threshold after finding book", ordinaryWins: 9, found: true, wantTarget: "combat_80_2"},
		{name: "switch to boss after threshold when book is missing", ordinaryWins: 10, wantTarget: "boss_80"},
		{name: "stop when threshold and book are both satisfied", ordinaryWins: 10, found: true, wantTarget: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := bossTechniqueRouteTarget(test.ordinaryWins, test.found, "combat_80_2", "boss_80"); got != test.wantTarget {
				t.Fatalf("bossTechniqueRouteTarget(%d, %t) = %q, want %q", test.ordinaryWins, test.found, got, test.wantTarget)
			}
		})
	}
}

type bossTechniqueAcquisitionRoute struct {
	Found                  bool
	Complete               bool
	Attempts               int
	OrdinaryAttempts       int
	BossAttempts           int
	OrdinaryWins           int
	OrdinaryWinsBeforeBoss int
	BossWins               int
	Deaths                 int
	SecondsToBook          int64
	ElapsedSeconds         int64
	RestockBatches         int
	RestockItems           int64
	RestockSeconds         int64
	RestockStones          int64
	RestockFailure         string
}

func bossTechniqueRouteTarget(ordinaryWins int, found bool, ordinaryID, bossID string) string {
	if ordinaryWins < 10 {
		return ordinaryID
	}
	if found {
		return ""
	}
	return bossID
}

func runBossTechniqueAcquisitionRoute(t *testing.T, techniqueID, enemyID, seed string, attemptCap int) bossTechniqueAcquisitionRoute {
	t.Helper()
	technique, ok := Catalog.Techniques[techniqueID]
	if !ok || technique.Passive || technique.Level != 80 {
		t.Fatalf("expected an 80-level branch technique, got %s", techniqueID)
	}
	stage := technique.Level
	branch := technique.Branch
	p := balancePlayerForBranch(stage, branch, true, seed)
	manualID := "book_" + techniqueID
	if p.Inventory[manualID] > 0 {
		t.Fatalf("target manual %s was preloaded", manualID)
	}
	bossID := fmt.Sprintf("boss_%d", stage)
	start := p.Last
	route := bossTechniqueAcquisitionRoute{}
	for attempt := 0; attempt < attemptCap; attempt++ {
		targetID := bossTechniqueRouteTarget(route.OrdinaryWins, route.Found, enemyID, bossID)
		if targetID == "" {
			break
		}
		ordinaryFight := route.OrdinaryWins < 10
		if ordinaryFight {
			route.OrdinaryAttempts++
		} else {
			if route.BossAttempts == 0 {
				route.OrdinaryWinsBeforeBoss = route.OrdinaryWins
			}
			route.BossAttempts++
		}
		fight := balanceEncounter(p, targetID)
		route.Attempts++
		switch fight.Outcome {
		case "success":
			if ordinaryFight {
				route.OrdinaryWins++
			} else {
				route.BossWins++
			}
		case "defeat":
			route.Deaths++
		case "retreat":
		default:
			t.Fatalf("unexpected boss-route outcome %q for %s", fight.Outcome, techniqueID)
		}
		if !route.Found && p.Inventory[manualID] > 0 {
			route.Found = true
			route.SecondsToBook = int64(p.Last.Sub(start) / time.Second)
		}
		if fight.RevivalSeconds > 0 {
			Advance(p, p.Last.Add(time.Duration(fight.RevivalSeconds)*time.Second))
			if p.Current != nil {
				if err := Command(p, Cmd{Type: "stop"}, p.Last); err != nil {
					t.Fatalf("stop after boss-route revival for %s: %v", techniqueID, err)
				}
			}
		}
		if route.Found && route.OrdinaryWins >= 10 {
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
	route.Complete = route.Found && route.OrdinaryWins >= 10
	route.ElapsedSeconds = int64(p.Last.Sub(start) / time.Second)
	return route
}

func TestBossTechniqueAcquisitionDoesNotSwitchBeforeOrdinaryWinGate(t *testing.T) {
	route := runBossTechniqueAcquisitionRoute(t, "technique_fire_80", "combat_80_2", "xiantu-boss-route-smoke-v1", 500)
	if route.BossAttempts > 0 && route.OrdinaryWinsBeforeBoss != 10 {
		t.Fatalf("boss route started after %d ordinary wins, want 10: %+v", route.OrdinaryWinsBeforeBoss, route)
	}
	if route.Attempts != route.OrdinaryAttempts+route.BossAttempts {
		t.Fatalf("encounter totals do not match strategy legs: %+v", route)
	}
	if route.Complete && (!route.Found || route.OrdinaryWins < 10) {
		t.Fatalf("route reported complete before both goals were met: %+v", route)
	}
}

func TestWriteBossTechniqueAcquisitionComparison(t *testing.T) {
	path := os.Getenv("XIANTU_BOSS_TECHNIQUE_REPORT")
	if path == "" {
		t.Skip("set XIANTU_BOSS_TECHNIQUE_REPORT to generate the boss route comparison")
	}
	const samples = 30
	const attemptCap = techniqueAcquisitionAttemptCap
	var out strings.Builder
	catalogJSON, _ := json.Marshal(Catalog)
	fmt.Fprintln(&out, "# 《仙途》80级普通怪与首领秘籍获取路线对照 · 2026-11-26")
	fmt.Fprintf(&out, "目录SHA256（Go序列化）：`%x`。12流派×4只指定普通怪×%d固定种子，合计%d组配对路线；每条路线最多%d场遭遇，普通路线和首领路线使用完全相同的种子、阶段装备及起始补给。\n\n", sha256.Sum256(catalogJSON), samples, len(branchIDs)*4*samples, attemptCap)
	fmt.Fprintln(&out, "普通路线持续挑战指定普通怪，直至取得80级流派手册并达到同区10场普通胜利；首领路线先用该普通怪取得10胜，若仍未获书则转刷首领，直至获书或达到同一遭遇上限。两条路线都使用真实战斗结算、胜利掉落、自采制作补货及180秒复活；库存任一补给低于5时补至20。未完成路线按已消耗全部遭遇时间纳入成本汇总。")
	fmt.Fprintln(&out, "所有目标手册均由普通怪按0.3%或首领按2%的目录掉率抽取；掉率只在获胜后结算。首领路线的十胜门槛只计普通胜利。该实验用于比较这一固定80级横截面下的实测路径成本与完成情况，不外推至完整养成，不据有限样本调整掉率或战斗数值。")
	fmt.Fprintln(&out, "\n## 各路线结果\n\n时间、遭遇、死亡和补货成本的统计均按30条样本计算，含达上限未完成路线；获书时间对未获书路线记为该路线结束时间，以保留截尾成本。时间统计格式为均值/P50/P90，分钟取一位小数。")
	fmt.Fprintln(&out, "\n|流派|普通目标|策略|获书/30|十胜且获书/30|补货阻塞|获书时间分钟|路线总时间分钟|总遭遇|普通遭遇|首领遭遇|死亡|补货批次|补货物品|补货净灵石|")
	fmt.Fprintln(&out, "|---|---|---|---:|---:|---:|---|---|---|---|---|---|---|---|---|")
	fmt.Fprintln(&out, "\n## 配对差值\n\n耗时差按“首领路线 − 普通路线”计算；负值表示首领路线更快。完成数为同一流派、目标怪和种子下完成首领路线/普通路线。")
	fmt.Fprintln(&out, "\n|流派|普通目标|首领更快/相同/更慢|首领路线总耗时减普通路线（分钟）|首领路线完成/普通路线完成|")
	fmt.Fprintln(&out, "|---|---|---:|---|---:|")
	allDeltas := make([]int64, 0, len(branchIDs)*4*samples)
	var allFaster, allEqual, allSlower, allBossComplete, allNormalComplete int
	for _, branch := range branchIDs {
		techniqueID := "technique_" + branch + "_80"
		for enemy := 1; enemy <= 4; enemy++ {
			enemyID := fmt.Sprintf("combat_80_%d", enemy)
			normalBook, bossBook := make([]int64, 0, samples), make([]int64, 0, samples)
			normalElapsed, bossElapsed, delta := make([]int64, 0, samples), make([]int64, 0, samples), make([]int64, 0, samples)
			normalAttempts, bossAttempts := make([]int64, 0, samples), make([]int64, 0, samples)
			bossOrdinaryAttempts, bossOnlyAttempts := make([]int64, 0, samples), make([]int64, 0, samples)
			normalDeaths, bossDeaths := make([]int64, 0, samples), make([]int64, 0, samples)
			normalBatches, bossBatches := make([]int64, 0, samples), make([]int64, 0, samples)
			normalItems, bossItems := make([]int64, 0, samples), make([]int64, 0, samples)
			normalStones, bossStones := make([]int64, 0, samples), make([]int64, 0, samples)
			var normalFound, normalReady, normalBlocked, bossFound, bossReady, bossBlocked int
			var faster, equal, slower int
			for sample := 0; sample < samples; sample++ {
				seed := fmt.Sprintf("xiantu-technique-acquisition-v1/%s/%d", techniqueID, sample)
				normal := runSustainableTechniqueAcquisitionRoute(t, techniqueID, enemyID, seed, attemptCap)
				boss := runBossTechniqueAcquisitionRoute(t, techniqueID, enemyID, seed, attemptCap)
				if boss.BossAttempts > 0 && boss.OrdinaryWinsBeforeBoss != 10 {
					t.Fatalf("%s/%s/%d switched to boss after %d ordinary wins", branch, enemyID, sample, boss.OrdinaryWinsBeforeBoss)
				}
				if boss.Attempts != boss.OrdinaryAttempts+boss.BossAttempts {
					t.Fatalf("%s/%s/%d boss-route encounter totals do not match its strategy legs", branch, enemyID, sample)
				}
				if boss.Complete && (!boss.Found || boss.OrdinaryWins < 10) {
					t.Fatalf("%s/%s/%d boss route reported complete before both goals were met", branch, enemyID, sample)
				}
				if normal.Found {
					normalFound++
				}
				if normal.BossReady {
					normalReady++
				}
				if normal.RestockFailure != "" {
					normalBlocked++
				}
				if boss.Found {
					bossFound++
				}
				if boss.Complete {
					bossReady++
				}
				if boss.RestockFailure != "" {
					bossBlocked++
				}
				bossOrdinaryAttempts = append(bossOrdinaryAttempts, int64(boss.OrdinaryAttempts))
				bossOnlyAttempts = append(bossOnlyAttempts, int64(boss.BossAttempts))
				normalTotal := normal.SecondsToBoss
				bossTotal := boss.ElapsedSeconds
				normalBookElapsed := normal.SecondsToBook
				if !normal.Found {
					normalBookElapsed = normalTotal
				}
				bossBookElapsed := boss.SecondsToBook
				if !boss.Found {
					bossBookElapsed = bossTotal
				}
				normalBook = append(normalBook, normalBookElapsed)
				bossBook = append(bossBook, bossBookElapsed)
				normalElapsed = append(normalElapsed, normalTotal)
				bossElapsed = append(bossElapsed, bossTotal)
				delta = append(delta, bossTotal-normalTotal)
				allDeltas = append(allDeltas, bossTotal-normalTotal)
				normalAttempts = append(normalAttempts, int64(normal.Attempts))
				bossAttempts = append(bossAttempts, int64(boss.Attempts))
				normalDeaths = append(normalDeaths, int64(normal.Deaths))
				bossDeaths = append(bossDeaths, int64(boss.Deaths))
				normalBatches = append(normalBatches, int64(normal.RestockBatches))
				bossBatches = append(bossBatches, int64(boss.RestockBatches))
				normalItems = append(normalItems, normal.RestockItems)
				bossItems = append(bossItems, boss.RestockItems)
				normalStones = append(normalStones, normal.RestockStones)
				bossStones = append(bossStones, boss.RestockStones)
				switch {
				case bossTotal < normalTotal:
					faster++
					allFaster++
				case bossTotal == normalTotal:
					equal++
					allEqual++
				default:
					slower++
					allSlower++
				}
				if boss.Complete {
					allBossComplete++
				}
				if normal.BossReady {
					allNormalComplete++
				}
			}
			fmt.Fprintf(&out, "\n|%s|`%s`|普通怪|%d/30|%d/30|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|\n", branch, enemyID, normalFound, normalReady, normalBlocked, acquisitionMinutes(normalBook), acquisitionMinutes(normalElapsed), acquisitionMetric(normalAttempts), acquisitionMetric(normalAttempts), acquisitionMetric(make([]int64, samples)), acquisitionMetric(normalDeaths), acquisitionMetric(normalBatches), acquisitionMetric(normalItems), acquisitionMetric(normalStones))
			fmt.Fprintf(&out, "|%s|`%s`|十胜后刷首领|%d/30|%d/30|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|\n", branch, enemyID, bossFound, bossReady, bossBlocked, acquisitionMinutes(bossBook), acquisitionMinutes(bossElapsed), acquisitionMetric(bossAttempts), acquisitionMetric(bossOrdinaryAttempts), acquisitionMetric(bossOnlyAttempts), acquisitionMetric(bossDeaths), acquisitionMetric(bossBatches), acquisitionMetric(bossItems), acquisitionMetric(bossStones))
			fmt.Fprintf(&out, "\n|%s|`%s`|%d/%d/%d|%s|%d/%d|\n", branch, enemyID, faster, equal, slower, acquisitionMinutes(delta), bossReady, normalReady)
		}
		t.Logf("boss-route comparison %s complete", branch)
	}
	fmt.Fprintf(&out, "\n\n全样本摘要：首领路线完成%d/%d，普通路线完成%d/%d；配对总耗时首领更快/相同/更慢为%d/%d/%d；首领路线减普通路线总耗时（分钟，均值/P50/P90）：%s。\n", allBossComplete, len(allDeltas), allNormalComplete, len(allDeltas), allFaster, allEqual, allSlower, acquisitionMinutes(allDeltas))
	fmt.Fprintln(&out, "\n## 复跑方式\n\n从仓库根目录运行：\n\n```powershell\n$env:XIANTU_BOSS_TECHNIQUE_REPORT = \"../../docs/design/data/xiantu-boss-technique-route-comparison-2026-11.md\"\ngo test ./internal/realm -run '^TestWriteBossTechniqueAcquisitionComparison$' -count=1 -v\nRemove-Item Env:XIANTU_BOSS_TECHNIQUE_REPORT\n```\n\n报告路径按 `internal/realm` 测试包工作目录解析。")
	if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
		t.Fatal(err)
	}
}
