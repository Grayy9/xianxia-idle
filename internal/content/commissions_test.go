package content

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestCommissionCatalogProvidesObtainableSevenTierChoices(t *testing.T) {
	c := Data()
	raw, _ := json.Marshal(c)
	var catalog struct {
		Commissions []struct {
			ID          string   `json:"id"`
			Route       string   `json:"route"`
			ActionIDs   []string `json:"action_ids"`
			ItemID      string   `json:"item_id"`
			Level       int      `json:"level"`
			Goal        int      `json:"goal"`
			Cultivation int64    `json:"cultivation"`
			Reputation  int64    `json:"reputation"`
		} `json:"commissions"`
	}
	// Decode the public API independently of the implementation's Go types.
	var rows map[string]json.RawMessage
	json.Unmarshal(raw, &rows)
	json.Unmarshal(rows["commissions"], &catalog.Commissions)
	if len(catalog.Commissions) != 56 {
		t.Fatalf("expected 56 repeatable choices, got %d", len(catalog.Commissions))
	}
	actions := map[string]Action{}
	for _, a := range c.Actions {
		actions[a.ID] = a
	}
	levels := map[int]int{1: 0, 10: 1, 20: 2, 35: 3, 50: 4, 65: 5, 80: 6}
	rewards := []int64{2, 5, 10, 20, 40, 80, 160}
	seen := map[string]bool{}
	for _, offer := range catalog.Commissions {
		if seen[offer.ID] {
			t.Fatal("duplicate", offer.ID)
		}
		seen[offer.ID] = true
		i, ok := levels[offer.Level]
		if !ok {
			t.Fatal("invalid tier", offer)
		}
		multiplier := map[string]int64{"gather": 1, "craft": 2, "hunt": 3}[offer.Route]
		if multiplier == 0 || offer.Cultivation != rewards[i]*multiplier || offer.Reputation != int64(i+1)*multiplier {
			t.Fatal("incorrect reward", offer)
		}
		if len(offer.ActionIDs) == 0 {
			t.Fatal("missing obtainable source", offer)
		}
		for _, id := range offer.ActionIDs {
			a, ok := actions[id]
			if !ok || a.Level != offer.Level {
				t.Fatal("wrong source", offer, id)
			}
			if offer.Route == "hunt" {
				if a.Kind != "combat" || a.Zone != fmt.Sprintf("zone_%d", offer.Level) || offer.Goal != 10 || offer.ItemID != "" {
					t.Fatal("invalid hunt", offer)
				}
			} else if a.Kind != offer.Route || a.Output != offer.ItemID || c.Items[a.Output].Slot != "" || offer.Goal != map[string]int{"gather": 24, "craft": 6}[offer.Route] {
				t.Fatal("invalid delivery", offer, a)
			}
		}
	}
}

func TestCommissionRewardBudgetForThirtyDays(t *testing.T) {
	// First three slots plus one new slot per eight hours, inclusive day 30.
	c := Data()
	raw, _ := json.Marshal(c)
	var snapshot struct {
		Offers []struct {
			Cultivation int64 `json:"cultivation"`
		} `json:"commissions"`
	}
	json.Unmarshal(raw, &snapshot)
	var maximum int64
	for _, offer := range snapshot.Offers {
		maximum = max(maximum, offer.Cultivation)
	}
	if maximum != 480 || maximum*3 != 1440 || maximum*(3+30*3) != 44640 {
		t.Fatal("reward budget changed", maximum)
	}
	for _, a := range c.Actions {
		if a.ID == "meditate_80" && maximum*3 >= a.Cultivation*4 {
			t.Fatal("daily bonus exceeds four meditation rounds")
		}
	}
}
