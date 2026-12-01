package action

import (
	"encoding/json"
	"reflect"
	"testing"
)

func atEncounter(kind string) *Run {
	r := fixture()
	r.Landmark = &Landmark{ID: "run_1:1", Kind: kind, X: 1050}
	r.Phase = "encounter"
	return r
}
func TestLandmarkDeckGuaranteesThreeKindsAndNoBossInterruption(t *testing.T) {
	r := fixture()
	seen := map[string]bool{}
	for i := 1; i <= 5; i++ {
		if i == 5 {
			if r.Landmark != nil {
				t.Fatal("boss got an encounter")
			}
			break
		}
		if r.Landmark == nil || r.Landmark.Used {
			t.Fatal("missing landmark", i)
		}
		if i <= 3 {
			seen[r.Landmark.Kind] = true
		}
		for j := range r.Enemies {
			r.Enemies[j].HP = 0
		}
		r.Player.X = 1850
		Step(r, Input{})
		if err := Choose(r, r.Offers[0], "steady"); err != nil {
			t.Fatal(err)
		}
	}
	if !seen["shop"] || !seen["spring"] || !seen["cache"] {
		t.Fatal("not all event kinds guaranteed", seen)
	}
}
func TestInteractionRequiresProximityAndCannotCancelFatalHit(t *testing.T) {
	r := fixture()
	r.Landmark = &Landmark{ID: "near", Kind: "spring", X: 1050}
	r.Enemies = nil
	Step(r, Input{Interact: true})
	if r.Phase != "fighting" {
		t.Fatal("interacted across map")
	}
	r.Player.X = 1050
	r.Player.Y = 100
	Step(r, Input{Interact: true})
	if r.Phase != "fighting" {
		t.Fatal("interacted from high platform")
	}
	r.Player.Y = 0
	Step(r, Input{Interact: true})
	if r.Phase != "encounter" || !Active(r) {
		t.Fatal("near interaction failed")
	}
	before := r.Tick
	Step(r, Input{Attack: true})
	if r.Tick != before {
		t.Fatal("choice screen advanced combat")
	}
	r = fixture()
	r.Landmark = &Landmark{ID: "fatal", Kind: "spring", X: 120}
	r.Player.HP = 1
	r.Enemies = r.Enemies[:1]
	r.Enemies[0].X = 180
	r.Enemies[0].Windup = 1
	r.Enemies[0].Facing = -1
	Step(r, Input{Interact: true})
	if r.Phase != "defeated" || r.Landmark.Used {
		t.Fatal("interaction escaped fatal damage")
	}
}
func TestShopChecksOfferBalanceAndCommitsOnlyOnePurchase(t *testing.T) {
	r := atEncounter("shop")
	r.Echoes = 5
	r.Landmark.Offers = []Offer{{ID: "spirit", Cost: 6}, {ID: "windblade", Cost: 12}}
	before, _ := json.Marshal(r)
	for _, id := range []string{"forged", "spirit"} {
		if err := ResolveEncounter(r, "run_1:1", id); err == nil {
			t.Fatal("invalid purchase", id)
		}
	}
	after, _ := json.Marshal(r)
	if string(before) != string(after) {
		t.Fatal("rejected purchase mutated state")
	}
	r.Echoes = 6
	if err := ResolveEncounter(r, "run_1:1", "spirit"); err != nil {
		t.Fatal(err)
	}
	if r.Echoes != 0 || !reflect.DeepEqual(r.Relics, []string{"spirit"}) || !r.Landmark.Used || r.Phase != "fighting" {
		t.Fatal("wrong purchase", r)
	}
	if err := ResolveEncounter(r, "run_1:1", "spirit"); err == nil {
		t.Fatal("purchased twice")
	}
}
func TestSpringAndCacheChoicesAreOneUse(t *testing.T) {
	for _, tc := range []struct {
		option string
		hp, mp int
	}{{"heal", 65, 10}, {"mana", 40, 22}, {"leave", 40, 10}} {
		r := atEncounter("spring")
		r.Player.HP = 40
		r.Player.MP = 10
		if err := ResolveEncounter(r, r.Landmark.ID, tc.option); err != nil {
			t.Fatal(err)
		}
		if r.Player.HP != tc.hp || r.Player.MP != tc.mp || !r.Landmark.Used {
			t.Fatal("wrong spring", tc, r.Player)
		}
	}
	r := atEncounter("spring")
	if err := ResolveEncounter(r, r.Landmark.ID, "heal"); err != nil || r.Player.HP != 100 {
		t.Fatal("spring overflow")
	}
	r = atEncounter("cache")
	if err := ResolveEncounter(r, r.Landmark.ID, "take"); err != nil || r.Echoes != 8 {
		t.Fatal("safe cache", err)
	}
	r = atEncounter("cache")
	count := len(r.Enemies)
	if err := ResolveEncounter(r, r.Landmark.ID, "awaken"); err != nil {
		t.Fatal(err)
	}
	e := r.Enemies[len(r.Enemies)-1]
	if len(r.Enemies) != count+1 || e.HP != 60 || e.EchoReward != 18 || r.Echoes != 0 || e.Boss {
		t.Fatal("wrong guardian", e)
	}
	if err := ResolveEncounter(r, r.Landmark.ID, "awaken"); err == nil || len(r.Enemies) != count+1 {
		t.Fatal("duplicated guardian")
	}
}
func TestEnemyEchoRewardIsOnceAndSurvivesJSON(t *testing.T) {
	r := fixture()
	r.Enemies = r.Enemies[:1]
	r.Enemies[0].HP = 0
	Step(r, Input{})
	if r.Echoes != 6 {
		t.Fatal("normal kill did not award echoes", r.Echoes)
	}
	b, _ := json.Marshal(r)
	var restored Run
	json.Unmarshal(b, &restored)
	for range 10 {
		Step(&restored, Input{})
	}
	if restored.Echoes != 6 {
		t.Fatal("restart paid kill twice")
	}
	restored.Enemies = append(restored.Enemies, Enemy{Boss: true, HP: 0})
	Step(&restored, Input{})
	if restored.Echoes != 24 {
		t.Fatal("boss echo reward", restored.Echoes)
	}
}
func TestRelicsChangeActualReachHealingDefenseCooldownAndMana(t *testing.T) {
	t.Run("reach", func(t *testing.T) {
		r := fixture()
		r.Relics = []string{"windblade"}
		r.Enemies = r.Enemies[:1]
		r.Enemies[0].X = 250
		Step(r, Input{Attack: true})
		if r.Enemies[0].HP != 20 {
			t.Fatal("windblade did not extend sword reach")
		}
	})
	t.Run("lotus", func(t *testing.T) {
		r := fixture()
		r.Relics = []string{"lotus"}
		r.Player.HP = 50
		r.Player.Combo = 2
		for i := range r.Enemies {
			r.Enemies[i].X = 180
		}
		Step(r, Input{Attack: true})
		if r.Player.HP != 52 {
			t.Fatal("combo must heal once per swing", r.Player.HP)
		}
	})
	t.Run("jade", func(t *testing.T) {
		r := fixture()
		r.Relics = []string{"jade"}
		hurt(r, 9)
		if r.Player.HP != 94 {
			t.Fatal("damage reduction absent")
		}
		r.Player.Invulnerable = 0
		hurt(r, 2)
		if r.Player.HP != 93 {
			t.Fatal("minimum damage bypassed")
		}
	})
	t.Run("windstep", func(t *testing.T) {
		r := fixture()
		r.Relics = []string{"windstep"}
		Step(r, Input{Dash: true})
		if r.Player.DashCD != 18 {
			t.Fatal("dash cooldown not reduced")
		}
	})
	t.Run("spirit", func(t *testing.T) {
		r := fixture()
		r.Relics = []string{"spirit"}
		r.Tick = 59
		r.Player.MP = 10
		Step(r, Input{})
		if r.Player.MP != 14 {
			t.Fatal("spirit regeneration absent")
		}
	})
}
func TestThunderHitsEachEnemyOncePerDashAndKeepsThatBoundaryAfterRestart(t *testing.T) {
	r := fixture()
	r.Relics = []string{"thunder"}
	r.Enemies = r.Enemies[:1]
	r.Enemies[0].X = 190
	Step(r, Input{Dash: true})
	if r.Enemies[0].HP != 27 {
		t.Fatal("dash contact did not hit", r.Enemies[0].HP)
	}
	b, _ := json.Marshal(r)
	var restored Run
	json.Unmarshal(b, &restored)
	Step(&restored, Input{})
	if restored.Enemies[0].HP != 27 {
		t.Fatal("same dash hit twice after restart")
	}
	restored.Player.Dashing = 0
	restored.Player.DashCD = 0
	restored.Player.Facing = -1
	Step(&restored, Input{Dash: true})
	if restored.Enemies[0].HP != 14 {
		t.Fatal("next dash could not hit again", restored.Enemies[0].HP)
	}
}

func TestThunderCanHitOnTheLastStepOfADash(t *testing.T) {
	r := fixture()
	r.Relics = []string{"thunder"}
	r.Enemies = r.Enemies[:1]
	r.Enemies[0].X = 380
	Step(r, Input{Dash: true})
	for range 3 {
		Step(r, Input{})
	}
	if r.Enemies[0].HP != 40 {
		t.Fatal("contact happened before last dash step")
	}
	Step(r, Input{})
	if r.Enemies[0].HP != 27 {
		t.Fatal("last dash step lost its contact hit")
	}
}

func TestLegacyActionJSONContinuesIntoANewEncounterRoom(t *testing.T) {
	r := fixture()
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"landmark", "encounter_deck", "echoes", "relics"} {
		delete(legacy, key)
	}
	// An old run has neither dash serials nor reward/contact markers.
	var player map[string]json.RawMessage
	json.Unmarshal(legacy["player"], &player)
	delete(player, "dash_serial")
	legacy["player"], _ = json.Marshal(player)
	for _, key := range []string{"enemies", "templates"} {
		var enemies []map[string]json.RawMessage
		json.Unmarshal(legacy[key], &enemies)
		for _, enemy := range enemies {
			for _, field := range []string{"rewarded", "echo_reward", "last_dash"} {
				delete(enemy, field)
			}
		}
		legacy[key], _ = json.Marshal(enemies)
	}
	raw, _ = json.Marshal(legacy)
	var restored Run
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Landmark != nil || restored.Echoes != 0 || len(restored.Relics) != 0 {
		t.Fatal("legacy fields did not default safely")
	}
	for i := range restored.Enemies {
		restored.Enemies[i].HP = 0
	}
	restored.Player.X = 1850
	Step(&restored, Input{})
	if restored.Phase != "choice" || restored.Echoes != 12 {
		t.Fatal("legacy room cannot complete", restored.Phase, restored.Echoes)
	}
	if err := Choose(&restored, restored.Offers[0], "steady"); err != nil {
		t.Fatal(err)
	}
	if restored.Room != 2 || restored.Landmark == nil || restored.Landmark.ID != "run_1:2" {
		t.Fatal("legacy run did not gain next room encounter")
	}
	restored.Player.X = 1050
	Step(&restored, Input{Interact: true})
	if restored.Phase != "encounter" {
		t.Fatal("new encounter cannot open after legacy load")
	}
}

func TestGuardianKillCreditsEighteenEchoesOnlyOnceAcrossReload(t *testing.T) {
	r := atEncounter("cache")
	r.Enemies = nil
	if err := ResolveEncounter(r, r.Landmark.ID, "awaken"); err != nil {
		t.Fatal(err)
	}
	r.Player.X = r.Enemies[0].X - 30
	for range 30 {
		Step(r, Input{Attack: true})
	}
	if r.Enemies[0].HP != 0 || r.Echoes != 18 || !r.Enemies[0].Rewarded {
		t.Fatal("guardian kill did not award exactly eighteen echoes", r.Echoes)
	}
	raw, _ := json.Marshal(r)
	var restored Run
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		Step(&restored, Input{Attack: true, Interact: true})
	}
	if restored.Echoes != 18 || len(restored.Enemies) != 1 || !restored.Landmark.Used {
		t.Fatal("reload duplicated guardian or kill reward", restored.Echoes)
	}
	if err := ResolveEncounter(&restored, restored.Landmark.ID, "awaken"); err == nil {
		t.Fatal("used cache summoned another guardian")
	}
}
