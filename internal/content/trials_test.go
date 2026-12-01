package content

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestTrialCatalogHasSevenThreeWaveCoursesAndBoundedRewards(t *testing.T) {
	c := Data()
	raw, _ := json.Marshal(c)
	var snapshot struct {
		Trials []struct {
			ID          string   `json:"id"`
			Level       int      `json:"level"`
			ActionIDs   []string `json:"action_ids"`
			Stones      int64    `json:"reward_stones"`
			Cultivation int64    `json:"reward_cultivation"`
		} `json:"trials"`
	}
	json.Unmarshal(raw, &snapshot)
	if len(snapshot.Trials) != 7 {
		t.Fatalf("expected seven trials, got %d", len(snapshot.Trials))
	}
	var stones, cultivation int64
	for i, trial := range snapshot.Trials {
		level := []int{1, 10, 20, 35, 50, 65, 80}[i]
		if trial.ID != fmt.Sprintf("trial_%d", level) || trial.Level != level || len(trial.ActionIDs) != 3 {
			t.Fatal("incorrect trial", trial)
		}
		want := []string{fmt.Sprintf("combat_%d_1", level), fmt.Sprintf("combat_%d_3", level), fmt.Sprintf("boss_%d", level)}
		for n, id := range trial.ActionIDs {
			if id != want[n] {
				t.Fatal("incorrect wave", trial)
			}
			found := false
			for _, a := range c.Actions {
				if a.ID == id {
					found = true
					if a.Kind != "combat" && a.Kind != "boss" {
						t.Fatal("not combat", a)
					}
				}
			}
			if !found {
				t.Fatal("unknown wave", id)
			}
		}
		if trial.Stones != []int64{10, 25, 50, 100, 200, 400, 800}[i] || trial.Cultivation != []int64{5, 20, 60, 160, 400, 1000, 2400}[i] {
			t.Fatal("incorrect reward", trial)
		}
		stones += trial.Stones
		cultivation += trial.Cultivation
	}
	if stones != 1585 || cultivation != 4045 {
		t.Fatal("unbounded first-clear budget", stones, cultivation)
	}
}
