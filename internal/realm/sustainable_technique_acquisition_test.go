package realm

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestWriteSustainableTechniqueAcquisitionScreen(t *testing.T) {
	path := os.Getenv("XIANTU_SUSTAINABLE_TECHNIQUE_REPORT")
	if path == "" {
		t.Skip("set XIANTU_SUSTAINABLE_TECHNIQUE_REPORT to generate the sustainable acquisition screen")
	}
	const samples = 30
	const attemptCap = techniqueAcquisitionAttemptCap
	var out strings.Builder
	catalogJSON, _ := json.Marshal(Catalog)
	fmt.Fprintln(&out, "# 《仙途》80级秘籍可持续获取路线筛查 · 2026-11-26")
	fmt.Fprintf(&out, "目录SHA256（Go序列化）：`%x`。12流派×4只普通怪×%d固定种子，共%d条路线；每条最多%d场战斗。\n\n", sha256.Sum256(catalogJSON), samples, len(branchIDs)*4*samples, attemptCap)
	fmt.Fprintln(&out, "每条路线从80级同档武器/重甲/气血佩饰、1级对应功法及20份灵膳/符箓/回灵露开始，目标80级流派手册不预置。所有区域普通怪均有该手册0.003掉率；分别用 `combat_80_1` 至 `combat_80_4` 为固定目标，获书后继续至同区10场普通胜利。战斗只在胜利后结算掉落，失败后等待真实180秒并复活。")
	fmt.Fprintln(&out, "每次战斗后，任一消耗品库存低于5时，通过真实采集/制作路线补至20；不假设市场供货。补货工作时间计入游戏时钟、经验与灵石变化，且工作时段自然恢复血蓝；战斗过程不恢复。补货失败会记录为资源/制作阻塞，封顶路线与失败路线保留在全样本成本分母中。路线按同一个流派/种子配对四只目标怪，用于比较选择目标的影响。")
	fmt.Fprintln(&out, "\n## 持续获取结果\n\n|流派|目标怪|取书成功/种子|首领就绪/种子|补货阻塞|达到上限未获书|获书胜场均值/P50/P90（成功样本）|获书总耗时分钟均值/P50/P90（成功样本）|总遭遇均值/P50/P90（全部样本）|死亡均值/P50/P90（全部样本）|补货批次均值/P50/P90|补货秒数均值/P50/P90|补货物品数均值/P50/P90|补货净灵石支出均值/P50/P90|")
	fmt.Fprintln(&out, "|---|---:|---:|---:|---:|---:|---|---|---|---|---|---|---|---|")
	for _, branch := range branchIDs {
		techniqueID := "technique_" + branch + "_80"
		for enemy := 1; enemy <= 4; enemy++ {
			var foundWins, elapsedToBook, attempts, deaths, restockBatches, restockSeconds, restockItems, restockStones []int64
			found, ready, blocked := 0, 0, 0
			for sample := 0; sample < samples; sample++ {
				seed := fmt.Sprintf("xiantu-technique-acquisition-v1/%s/%d", techniqueID, sample)
				route := runSustainableTechniqueAcquisitionRoute(t, techniqueID, fmt.Sprintf("combat_80_%d", enemy), seed, attemptCap)
				attempts = append(attempts, int64(route.Attempts))
				deaths = append(deaths, int64(route.Deaths))
				restockBatches = append(restockBatches, int64(route.RestockBatches))
				restockSeconds = append(restockSeconds, route.RestockSeconds)
				restockItems = append(restockItems, route.RestockItems)
				restockStones = append(restockStones, route.RestockStones)
				if route.RestockFailure != "" {
					blocked++
				}
				if route.Found {
					found++
					foundWins = append(foundWins, int64(route.WinsToBook))
					elapsedToBook = append(elapsedToBook, route.SecondsToBook)
				}
				if route.BossReady {
					ready++
				}
			}
			fmt.Fprintf(&out, "|%s|`combat_80_%d`|%d/%d|%d/%d|%d|%d|%s|%s|%s|%s|%s|%s|%s|%s|\n",
				branch, enemy, found, samples, ready, samples, blocked, samples-found-blocked,
				acquisitionMetric(foundWins), acquisitionMinutes(elapsedToBook), acquisitionMetric(attempts), acquisitionMetric(deaths), acquisitionMetric(restockBatches), acquisitionMetric(restockSeconds), acquisitionMetric(restockItems), acquisitionMetric(restockStones))
		}
		t.Logf("sustainable acquisition %s complete", branch)
	}
	fmt.Fprintln(&out, "\n## 解释边界\n\n本筛查只覆盖80级阶段横截面，不含角色从1级成长至80级的时间。每条路线将同档设备与初始补给预备好；后续补货确实执行自采/制作，但不执行主动治疗/吐纳，生产动作的时钟自然回血属于游戏现行行为。每格30种子用于比较路线并查找阻塞，不作为精确掉率估计或数值平衡裁决。获书胜场/耗时仅对获书路线计算；尝试、死亡、补货成本均按全部30个种子计算。")
	if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
		t.Fatal(err)
	}
}
