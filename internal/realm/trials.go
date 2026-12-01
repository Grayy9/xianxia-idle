package realm

import (
	"errors"
	"fmt"
	"math"
	"xianxia-idle/internal/battle"
	"xianxia-idle/internal/content"
)

type TrialRun struct {
	ID    string `json:"id"`
	Vow   string `json:"vow,omitempty"`
	Wave  int    `json:"wave"`
	Ticks int    `json:"ticks"`
}

type TrialRecord struct {
	Clears      int64  `json:"clears"`
	BestTicks   int    `json:"best_ticks"`
	LastOutcome string `json:"last_outcome"`
	LastWaves   int    `json:"last_waves"`
	LastTicks   int    `json:"last_ticks"`
	Claimed     bool   `json:"claimed"`
}

type TrialStatus struct {
	TrialRecord
	CanStart bool `json:"can_start"`
	Ready    bool `json:"ready"`
}

func trialByID(id string) (content.Trial, bool) {
	for _, t := range Catalog.Trials {
		if t.ID == id {
			return t, true
		}
	}
	return content.Trial{}, false
}

func trialVowByID(id string) (content.TrialVow, bool) {
	for _, v := range Catalog.TrialVows {
		if v.ID == id {
			return v, true
		}
	}
	return content.TrialVow{}, false
}

func currentTrialVow(c *Current) content.TrialVow {
	if c.Trial == nil {
		return content.TrialVow{}
	}
	v, _ := trialVowByID(c.Trial.Vow)
	return v
}

func trialRecordID(id, vow string) string {
	if vow == "" {
		return id
	}
	return id + ":" + vow
}

func TrialStatuses(p *State) map[string]TrialStatus {
	out := make(map[string]TrialStatus, len(Catalog.Trials)*len(Catalog.TrialVows))
	for _, t := range Catalog.Trials {
		for _, v := range Catalog.TrialVows {
			id := trialRecordID(t.ID, v.ID)
			r := p.Trials[id]
			out[id] = TrialStatus{TrialRecord: r, CanStart: p.Current == nil && len(p.Queue) == 0 && p.HP > 0, Ready: v.ID == "" && r.Clears > 0 && !r.Claimed}
		}
	}
	return out
}

func startTrial(p *State, id, vow string) error {
	t, ok := trialByID(id)
	if !ok {
		return Invalid
	}
	v, ok := trialVowByID(vow)
	if !ok {
		return Invalid
	}
	if p.Current != nil || len(p.Queue) > 0 {
		return errors.New("请先完成或停止当前行动并清空队列")
	}
	if p.HP <= 0 {
		return errors.New("生命不足，请先恢复后挑战")
	}
	prepareTrialWave(p, &TrialRun{ID: id, Vow: vow}, t)
	log(p, "进入"+t.Title+" · "+v.Title+"，连续三阵，阵间不自然回复")
	return nil
}

func prepareTrialWave(p *State, run *TrialRun, t content.Trial) {
	a := actions[t.ActionIDs[run.Wave]]
	p.Current = &Current{Job: Job{ActionID: a.ID, Count: 1}, Phase: "preparing", DurationMS: int64(a.Seconds) * 1000, RemainingMS: int64(a.Seconds) * 1000, Trial: run}
	log(p, fmt.Sprintf("试炼第%d/%d阵：%s", run.Wave+1, len(t.ActionIDs), a.Name))
}

func finishTrial(p *State, outcome string) {
	c := p.Current
	run := c.Trial
	if p.Trials == nil {
		p.Trials = map[string]TrialRecord{}
	}
	key := trialRecordID(run.ID, run.Vow)
	r := p.Trials[key]
	r.LastOutcome = outcome
	r.LastWaves = run.Wave
	r.LastTicks = run.Ticks
	if outcome == "cleared" {
		if r.Clears < math.MaxInt64 {
			r.Clears++
		}
		if r.BestTicks == 0 || run.Ticks < r.BestTicks {
			r.BestTicks = run.Ticks
		}
		if run.Vow == "" {
			log(p, fmt.Sprintf("问道试炼通关 · 共%d回合，首通奖励可在试炼页领取", run.Ticks))
		} else {
			v, _ := trialVowByID(run.Vow)
			log(p, fmt.Sprintf("问道试炼 · %s通关留印 · 共%d回合", v.Title, run.Ticks))
		}
	} else {
		log(p, fmt.Sprintf("问道试炼结束：%s · 已过%d阵 · 共%d回合", map[string]string{"defeat": "战败", "retreat": "撤退", "abandoned": "主动退出"}[outcome], run.Wave, run.Ticks))
	}
	p.Trials[key] = r
	Refresh(p)
	p.Current = nil
}

func trialCombatResult(p *State, r battle.Result) {
	c := p.Current
	run := c.Trial
	run.Ticks += c.Fight.Tick
	if r.Win {
		run.Wave++
		t, _ := trialByID(run.ID)
		if run.Wave == len(t.ActionIDs) {
			finishTrial(p, "cleared")
		} else {
			prepareTrialWave(p, run, t)
		}
	} else if r.Retreat {
		finishTrial(p, "retreat")
	} else {
		p.Deaths++
		// Record defeat now while retaining the recovery clock in Current.
		finishTrial(p, "defeat")
		c.Fight = nil
		c.Phase = "reviving"
		c.DurationMS = 180000
		c.RemainingMS = 180000
		p.Current = c
		log(p, "试炼战败，180秒恢复后结束本次挑战")
	}
}

func claimTrial(p *State, id, vow string) error {
	t, ok := trialByID(id)
	if !ok {
		return Invalid
	}
	if vow != "" {
		return errors.New("戒律通关留印，不发首通资源；请在常规三阵领取常规首通奖励")
	}
	r := p.Trials[id]
	if r.Claimed {
		return errors.New("该试炼首通奖励已领取")
	}
	if r.Clears < 1 {
		return errors.New("尚未通关该试炼")
	}
	if p.Stones > math.MaxInt64-t.RewardStones || p.Cultivation > math.MaxInt64-t.RewardCultivation {
		return errors.New("资源已达上限，暂不能领取")
	}
	r.Claimed = true
	p.Trials[id] = r
	p.Stones += t.RewardStones
	p.Cultivation += t.RewardCultivation
	log(p, fmt.Sprintf("领取%s首通奖励 · 灵石 +%d · 修为 +%d", t.Title, t.RewardStones, t.RewardCultivation))
	return nil
}
