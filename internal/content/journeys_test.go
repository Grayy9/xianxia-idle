package content

import (
	"encoding/json"
	"strconv"
	"testing"
)

func TestJourneyCatalogHasReachableIndependentRoutes(t *testing.T) {
	raw, err := json.Marshal(Data())
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Journeys []struct {
			ID                string   `json:"id"`
			Route             string   `json:"route"`
			Level             int      `json:"level"`
			Goal              int      `json:"goal"`
			ActionIDs         []string `json:"action_ids"`
			Zone              string   `json:"zone"`
			RewardStones      int64    `json:"reward_stones"`
			RewardCultivation int64    `json:"reward_cultivation"`
		} `json:"journeys"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Journeys) != 21 {
		t.Fatalf("want three routes across seven tiers, got %d journeys", len(catalog.Journeys))
	}
	data := Data()
	actions := map[string]Action{}
	for _, a := range data.Actions {
		actions[a.ID] = a
	}
	seen := map[string]bool{}
	for _, j := range catalog.Journeys {
		if j.ID == "" || seen[j.ID] || j.RewardStones <= 0 || j.RewardCultivation <= 0 {
			t.Fatalf("invalid journey: %+v", j)
		}
		seen[j.ID] = true
		switch j.Route {
		case "gather", "craft":
			if len(j.ActionIDs) == 0 || j.Goal != map[string]int{"gather": 20, "craft": 10}[j.Route] {
				t.Fatalf("journey has no actionable goal: %+v", j)
			}
			for _, id := range j.ActionIDs {
				a, ok := actions[id]
				if !ok || a.Kind != j.Route || a.Level != j.Level {
					t.Fatalf("%s counts unrelated action %s", j.ID, id)
				}
			}
		case "boss":
			a, ok := actions["boss_"+strconv.Itoa(j.Level)]
			if !ok || a.Zone != j.Zone || j.Zone == "" || j.Goal != 1 {
				t.Fatalf("boss journey has no regional encounter: %+v", j)
			}
		default:
			t.Fatalf("unknown journey route %q", j.Route)
		}
	}
}
