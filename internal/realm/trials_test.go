package realm

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func trialCommand(kind, id string) Cmd {
	var c Cmd
	json.Unmarshal([]byte(fmt.Sprintf(`{"type":%q,"trial_id":%q}`, kind, id)), &c)
	return c
}

func TestTrialDefeatRecoversFor180SecondsThenStopsWithoutRetry(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("试炼战败", "seed", now)
	if err := Command(p, trialCommand("trial_start", "trial_80"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(30*time.Second))
	if p.Current == nil || p.Current.Phase != "reviving" || p.Deaths != 1 || p.Trials["trial_80"].LastOutcome != "defeat" {
		t.Fatal("expected trial defeat", p.Current, p.Trials, p.Events)
	}
	remaining := p.Current.RemainingMS
	for _, c := range []Cmd{{Type: "stop"}, {Type: "start", ActionID: "herb_1"}, {Type: "enqueue", ActionID: "herb_1"}, trialCommand("trial_start", "trial_1")} {
		before := Clone(p)
		if err := Command(p, c, p.Last); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("bypassed trial recovery", c, err)
		}
	}
	end := p.Last.Add(time.Duration(remaining) * time.Millisecond)
	Advance(p, end.Add(-time.Millisecond))
	if p.Current == nil || p.Current.RemainingMS != 1 {
		t.Fatal("recovered too soon", p.Current)
	}
	Advance(p, end)
	if p.Current != nil || p.HP != p.MaxHP || p.MP != p.MaxMP || p.Deaths != 1 || p.Trials["trial_80"].Clears != 0 {
		t.Fatal("trial did not finish recovery exactly once", p.Current, p.Trials)
	}
}

func TestTrialWaveTransitionPreservesVitalsAndUsesNormalSupplies(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	p.HP = p.MaxHP / 2
	p.MP = 0
	p.Inventory["food_1"] = 1
	p.Inventory["talisman_1"] = 3
	p.Consumables["food"] = "food_1"
	p.Consumables["talisman"] = "talisman_1"
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	for second := 1; second <= 200 && p.Current != nil; second++ {
		Advance(p, now.Add(time.Duration(second)*time.Second))
		if p.Current != nil && p.Current.Phase == "preparing" && p.Current.Trial.Wave == 1 {
			hp, mp := p.HP, p.MP
			Advance(p, p.Last.Add(time.Second))
			if p.HP != hp || p.MP != mp {
				t.Fatal("vitals changed between waves", hp, p.HP, mp, p.MP)
			}
			break
		}
	}
	Advance(p, now.Add(200*time.Second))
	if p.Trials["trial_1"].Clears != 1 || p.Inventory["food_1"] != 0 || p.FoodCharges != 7 || p.Inventory["talisman_1"] != 0 {
		t.Fatal("supplies not charged per battle", p.Trials, p.Inventory, p.FoodCharges)
	}
}

func TestTrialPartitionAndMidFightSerializationAreEquivalent(t *testing.T) {
	now := time.Unix(1000, 0)
	a := trialFighter(now)
	if err := Command(a, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	Advance(a, now.Add(6*time.Second))
	b := Clone(a)
	Advance(a, now.Add(200*time.Second))
	for second := 7; second <= 200; second++ {
		Advance(b, now.Add(time.Duration(second)*time.Second))
	}
	if !reflect.DeepEqual(Clone(a), Clone(b)) {
		t.Fatal("trial online/offline or restore diverged", a.Trials, b.Trials)
	}
	c := Clone(b)
	c.Trials = nil
	if TrialStatuses(c)["trial_1"].Ready {
		t.Fatal("legacy empty trial data invented first clear")
	}
	if err := Command(c, trialCommand("trial_claim", "trial_1"), c.Last); err == nil {
		t.Fatal("unearned clear claim")
	}
}

func TestTrialRetreatAndStopRecordOnceAndBestScoreOnlyImproves(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(5*time.Second))
	// Pin the engine's actual retreat branch without waiting 120 ordinary turns.
	f := p.Current.Fight
	f.Tick = 119
	f.Player.Actor.Stats.Physical = 1
	f.Player.Actor.Stats.Magic = 1
	f.Monster.Actor.Stats.HP = 1000000
	f.Monster.Actor.CurrentHP = 1000000
	f.Monster.Actor.Stats.Defense = 1000000
	f.Monster.Actor.Stats.Physical = 1
	f.Monster.Actor.Stats.Magic = 1
	Advance(p, now.Add(6*time.Second))
	if p.Current != nil || p.Trials["trial_1"].LastOutcome != "retreat" || p.Trials["trial_1"].Clears != 0 {
		t.Fatal("retreat must end trial", p.Current, p.Trials)
	}
	p.HP = p.MaxHP
	if err := Command(p, trialCommand("trial_start", "trial_1"), p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "stop"}, p.Last); err != nil || p.Trials["trial_1"].LastOutcome != "abandoned" || p.Current != nil {
		t.Fatal("exit not recorded", err, p.Trials)
	}
	p.Trials["trial_1"] = TrialRecord{Clears: 2, BestTicks: 1, Claimed: true}
	if err := Command(p, trialCommand("trial_start", "trial_1"), p.Last); err != nil {
		t.Fatal(err)
	}
	Advance(p, p.Last.Add(time.Hour))
	r := p.Trials["trial_1"]
	if r.Clears != 3 || r.BestTicks != 1 || !r.Claimed || r.LastWaves != 3 || r.LastTicks < 3 {
		t.Fatal("replay reset best/claim", r)
	}
}

func TestTrialRewardRejectsInvalidAndOverflowWithoutMutation(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, id := range []string{"", "trial_unknown", "trial_1"} {
		p := trialFighter(now)
		before := Clone(p)
		if err := Command(p, trialCommand("trial_claim", id), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("invalid claim mutated state", id, err)
		}
	}
	for _, stoneOverflow := range []bool{true, false} {
		p := trialFighter(now)
		p.Trials = map[string]TrialRecord{"trial_1": {Clears: 1}}
		if stoneOverflow {
			p.Stones = math.MaxInt64
		} else {
			p.Cultivation = math.MaxInt64
		}
		before := Clone(p)
		if err := Command(p, trialCommand("trial_claim", "trial_1"), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("overflow mutated state", err)
		}
	}
}

func TestTrialLastFoodChargeExpiresBeforeIdleRecovery(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	p.Food = "food_80"
	p.FoodCharges = 3
	Refresh(p)
	p.HP = p.MaxHP
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(time.Hour))
	if p.Trials["trial_1"].Clears != 1 || p.FoodCharges != 0 || p.MaxHP != stats(p).HP || p.HP > stats(p).HP {
		t.Fatal("expired food left inflated HP after trial", p.FoodCharges, p.HP, p.MaxHP, stats(p).HP)
	}
}

func trialFighter(now time.Time) *State {
	p := New("试炼道友", "trial-seed", now)
	for _, id := range dimensions {
		p.Dimensions[id] = Progress("99999999")
	}
	Refresh(p)
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	return p
}

func TestTrialStartsWithoutBossGateAndCannotBecomeOrdinaryCombat(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal("trial must start without ordinary wins", err)
	}
	if p.Current == nil || p.Current.ActionID != "combat_1_1" || p.Current.Phase != "preparing" {
		t.Fatal("first wave not prepared", p.Current)
	}
	for _, kind := range []string{"start", "enqueue"} {
		before := Clone(p)
		if err := Command(p, Cmd{Type: kind, ActionID: "herb_1", Count: 1}, now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("trial became ordinary activity", kind, err)
		}
	}
}

func TestTrialWinningThreeWavesDoesNotAwardOrdinaryProgress(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	before := Clone(p)
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(time.Hour))
	if p.Current != nil {
		t.Fatal("trial repeated after clear", p.Current)
	}
	if p.Stones != before.Stones || p.Cultivation != before.Cultivation || len(p.Equipment) != 0 || len(p.Inventory) != 0 || len(p.WinProgress) != 0 || len(p.BossWins) != 0 || len(p.CombatWins) != 0 || !reflect.DeepEqual(p.Skills, before.Skills) || !reflect.DeepEqual(p.Dimensions, before.Dimensions) || !reflect.DeepEqual(p.Branches, before.Branches) {
		t.Fatal("trial granted ordinary reward/progress", p)
	}
	if err := Command(p, trialCommand("trial_claim", "trial_1"), p.Last); err != nil || p.Stones != 30 || p.Cultivation != 5 {
		t.Fatal("clear must unlock bounded first reward", err, p.Stones, p.Cultivation)
	}
	before = Clone(p)
	if err := Command(p, trialCommand("trial_claim", "trial_1"), p.Last); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("trial replay paid twice", err)
	}
}

func TestTrialCannotReplaceExistingScheduleAndDoesNotHealPreparation(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 10}, now); err != nil {
		t.Fatal(err)
	}
	before := Clone(p)
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("trial replaced existing work", err)
	}
	if err := Command(p, Cmd{Type: "stop"}, now); err != nil {
		t.Fatal(err)
	}
	p.HP = p.MaxHP / 2
	p.MP = p.MaxMP / 2
	hp, mp := p.HP, p.MP
	if err := Command(p, trialCommand("trial_start", "trial_1"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(4*time.Second))
	if p.HP != hp || p.MP != mp {
		t.Fatal("trial preparation healed for free", hp, p.HP, mp, p.MP)
	}
}
