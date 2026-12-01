package realm

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"
)

func vowCommand(kind, id, vow string) Cmd {
	var c Cmd
	json.Unmarshal([]byte(fmt.Sprintf(`{"type":%q,"trial_id":%q,"trial_vow":%q}`, kind, id, vow)), &c)
	return c
}

func TestTrialVowsEnforceActualSupplyMatrix(t *testing.T) {
	for _, tc := range []struct {
		vow              string
		potion, talisman int64
	}{{"", 0, 0}, {"no_potion", 3, 0}, {"no_talisman", 0, 3}, {"no_potion_talisman", 3, 3}} {
		t.Run(tc.vow, func(t *testing.T) {
			now := time.Unix(1000, 0)
			p := trialFighter(now)
			p.MP = 0
			p.Inventory["mana_dew"] = 3
			p.Inventory["talisman_1"] = 3
			p.Inventory["food_1"] = 1
			p.Consumables["potion"] = "mana_dew"
			p.Consumables["talisman"] = "talisman_1"
			p.Consumables["food"] = "food_1"
			config := maps.Clone(p.Consumables)
			if err := Command(p, vowCommand("trial_start", "trial_1", tc.vow), now); err != nil {
				t.Fatal(err)
			}
			Advance(p, now.Add(6*time.Second))
			// First real combat tick must apply only allowed supplies.
			if (tc.potion == 3 && p.Inventory["mana_dew"] != 3) || (tc.potion == 0 && p.Inventory["mana_dew"] != 2) {
				t.Fatal("potion restriction ignored", p.Inventory)
			}
			if (tc.talisman == 3 && p.Inventory["talisman_1"] != 3) || (tc.talisman == 0 && p.Inventory["talisman_1"] != 2) {
				t.Fatal("talisman restriction ignored", p.Inventory)
			}
			if tc.vow == "no_potion_talisman" && p.MP != 0 {
				t.Fatal("forbidden restore MP still applied", p.MP)
			}
			Advance(p, now.Add(time.Hour))
			key := "trial_1"
			if tc.vow != "" {
				key += ":" + tc.vow
			}
			if p.Trials[key].Clears != 1 || p.Current != nil {
				t.Fatal("mode record missing", p.Trials)
			}
			if p.Inventory["talisman_1"] != tc.talisman || p.Inventory["food_1"] != 0 || p.FoodCharges != 7 {
				t.Fatal("three-wave supplies differ", p.Inventory, p.FoodCharges)
			}
			if !reflect.DeepEqual(config, p.Consumables) {
				t.Fatal("vow erased saved supply choices")
			}
			if p.Stones != 20 || p.Cultivation != 0 || len(p.CombatWins) != 0 || len(p.BossWins) != 0 {
				t.Fatal("vow granted ordinary rewards", p)
			}
		})
	}
}

func TestTrialVowsValidateModesAndCannotClaimNormalRewards(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, kind := range []string{"trial_start", "trial_claim"} {
		p := trialFighter(now)
		p.Trials = map[string]TrialRecord{"trial_1": {Clears: 1}, "trial_1:no_potion": {Clears: 1}}
		before := Clone(p)
		if err := Command(p, vowCommand(kind, "trial_1", "unknown"), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("unknown mode accepted", kind, err)
		}
	}
	p := trialFighter(now)
	if err := Command(p, vowCommand("trial_start", "trial_1", "no_potion_talisman"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(time.Hour))
	if TrialStatuses(p)["trial_1"].Ready || TrialStatuses(p)["trial_1:no_potion_talisman"].Ready {
		t.Fatal("vow invented reward eligibility")
	}
	for _, vow := range []string{"", "no_potion_talisman"} {
		before := Clone(p)
		if err := Command(p, vowCommand("trial_claim", "trial_1", vow), p.Last); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("vow clear paid reward", vow, err)
		}
	}
	p.Trials["trial_1"] = TrialRecord{Clears: 1}
	before := Clone(p)
	if err := Command(p, vowCommand("trial_claim", "trial_1", "no_potion_talisman"), p.Last); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("vow claim consumed normal reward", err)
	}
	if err := Command(p, trialCommand("trial_claim", "trial_1"), p.Last); err != nil || p.Stones != 30 {
		t.Fatal("legacy normal reward broken", err)
	}
}

func TestTrialVowsBlockEveryOpeningTalismanEffect(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, vow := range []string{"no_talisman", "no_potion_talisman"} {
		for _, id := range []string{"talisman_1", "talisman_10", "talisman_20", "talisman_35", "talisman_50", "talisman_65", "talisman_80", "fire_talisman", "corrode_talisman"} {
			t.Run(vow+"/"+id, func(t *testing.T) {
				p := trialFighter(now)
				p.MP = 0
				baseline := Clone(p)
				p.Inventory[id] = 1
				p.Consumables["talisman"] = id
				if err := Command(p, vowCommand("trial_start", "trial_1", vow), now); err != nil {
					t.Fatal(err)
				}
				if err := Command(baseline, trialCommand("trial_start", "trial_1"), now); err != nil {
					t.Fatal(err)
				}
				Advance(p, now.Add(5*time.Second))
				Advance(baseline, now.Add(5*time.Second))
				if p.Inventory[id] != 1 || !reflect.DeepEqual(p.Current.Fight, baseline.Current.Fight) {
					t.Fatal("forbidden talisman changed opening battle", id)
				}
				before := Clone(p)
				if err := Command(p, trialCommand("trial_start", "trial_1"), p.Last); err == nil || !reflect.DeepEqual(before, Clone(p)) {
					t.Fatal("changed mode during a live trial", err)
				}
			})
		}
	}
}

func TestTrialVowsRestoreMidCombatAndKeepScoresSeparate(t *testing.T) {
	now := time.Unix(1000, 0)
	p := trialFighter(now)
	p.Trials = map[string]TrialRecord{"trial_1": {Clears: 2, BestTicks: 1, Claimed: true}, "trial_1:no_talisman": {Clears: 1, BestTicks: 2}}
	beforeNormal, beforeOther := p.Trials["trial_1"], p.Trials["trial_1:no_talisman"]
	p.MP = 0
	p.Inventory["mana_dew"], p.Inventory["talisman_1"] = 4, 4
	p.Consumables["potion"], p.Consumables["talisman"] = "mana_dew", "talisman_1"
	if err := Command(p, vowCommand("trial_start", "trial_1", "no_potion_talisman"), now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(6*time.Second))
	restored := Clone(p)
	Advance(p, now.Add(200*time.Second))
	for second := 7; second <= 200; second++ {
		Advance(restored, now.Add(time.Duration(second)*time.Second))
	}
	if !reflect.DeepEqual(Clone(p), Clone(restored)) {
		t.Fatal("vow differs across offline/JSON restore")
	}
	if p.Trials["trial_1:no_potion_talisman"].Clears != 1 || p.Trials["trial_1"] != beforeNormal || p.Trials["trial_1:no_talisman"] != beforeOther {
		t.Fatal("mode score leaked", p.Trials)
	}
	if p.Inventory["mana_dew"] != 4 || p.Inventory["talisman_1"] != 4 {
		t.Fatal("restore bypassed vow")
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	p.MP = 0
	Advance(p, p.Last.Add(6*time.Second))
	if p.Inventory["mana_dew"] != 3 || p.Inventory["talisman_1"] != 3 {
		t.Fatal("vow leaked into ordinary battle", p.Inventory)
	}
}
