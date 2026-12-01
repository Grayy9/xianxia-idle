package realm

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestGatherPersistAndNoReplay(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(6*time.Second))
	if p.Inventory["herb"] < 3 || p.Inventory["herb"] > 6 {
		t.Fatal(p.Inventory)
	}
	b, _ := json.Marshal(p)
	var q State
	json.Unmarshal(b, &q)
	Advance(&q, now.Add(6*time.Second))
	if q.Inventory["herb"] != p.Inventory["herb"] {
		t.Fatal("replayed")
	}
}
func TestLockReserveRefund(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if Command(p, Cmd{Type: "start", ActionID: "herb_80"}, now) == nil {
		t.Fatal("level gate missing")
	}
	p.Inventory["herb"] = 3
	if err := Command(p, Cmd{Type: "start", ActionID: "alchemy_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	if p.Inventory["herb"] != 0 || p.Stones != 18 {
		t.Fatal("not reserved")
	}
	Command(p, Cmd{Type: "stop"}, now)
	if p.Inventory["herb"] != 3 || p.Stones != 20 {
		t.Fatal("not refunded")
	}
}
func TestBigXP(t *testing.T) {
	v := Progress("100000000000")
	if v.Level != 200 {
		t.Fatal(v)
	}
	v = Progress("200000000000")
	if v.Level <= 200 {
		t.Fatal("capped")
	}
}
func TestFightAndBossGate(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if Command(p, Cmd{Type: "start", ActionID: "combat_80_1", Count: 1}, now) != nil {
		t.Fatal("combat level gated")
	}
	Command(p, Cmd{Type: "stop"}, now)
	if Command(p, Cmd{Type: "start", ActionID: "meditate_1"}, now) == nil {
		t.Fatal("meditation not locked")
	}
	Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, now)
	Advance(p, now.Add(300*time.Second))
	if p.WinProgress["zone_1"] < 1 {
		t.Fatal(p.Events)
	}
}
func TestRevivalCannotBeBypassedAndRetries(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	Command(p, Cmd{Type: "start", ActionID: "combat_80_1", Count: 1}, now)
	Advance(p, now.Add(25*time.Second))
	if p.Current == nil || p.Current.Phase != "reviving" {
		t.Fatal(p.Current, p.Events)
	}
	if err := Command(p, Cmd{Type: "stop"}, p.Last); err == nil {
		t.Fatal("bypassed revival")
	}
	Advance(p, p.Last.Add(180*time.Second))
	if p.HP <= 0 {
		t.Fatal("not revived")
	}
	if p.BossWins["zone_80"] || p.WinProgress["zone_80"] > 0 {
		t.Fatal("defeat awarded")
	}
	if p.Deaths != 1 {
		t.Fatalf("defeat count missing: %d", p.Deaths)
	}
}
func TestToolAndTeaShortenDuration(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	p.Skills["herb"] = Progress("1693774")
	p.Equipment = append(p.Equipment, Equipment{ID: "tool", ItemID: "tool_herb_80"})
	p.Equipped["tool"] = "tool"
	p.Inventory["tea_speed_80"] = 1
	p.Consumables["tea_speed"] = "tea_speed_80"
	Command(p, Cmd{Type: "start", ActionID: "herb_80", Count: 1}, now)
	if p.Current.DurationMS != 14000 || p.TeaCharges["tea_speed"] != 99 {
		t.Fatal(p.Current, p.TeaCharges)
	}
	Advance(p, now.Add(14*time.Second))
	if p.Inventory["herb_80"] != 1 {
		t.Fatal(p.Inventory)
	}
}
func TestOfflinePartitionEquivalent(t *testing.T) {
	now := time.Unix(1000, 0)
	a := New("仙人", "seed", now)
	Command(a, Cmd{Type: "start", ActionID: "herb_1"}, now)
	b := Clone(a)
	Advance(a, now.Add(time.Hour))
	for i := 1; i <= 3600; i++ {
		Advance(b, now.Add(time.Duration(i)*time.Second))
	}
	if a.Inventory["herb"] != b.Inventory["herb"] || a.Skills["herb"] != b.Skills["herb"] || a.Rolls != b.Rolls {
		t.Fatal("online/offline mismatch")
	}
}
func TestQueueStartsWhenElapsedExactlyMatchesRound(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, now)
	Command(p, Cmd{Type: "enqueue", ActionID: "wood_1", Count: 1}, now)
	Advance(p, now.Add(6*time.Second))
	if p.Current == nil || p.Current.ActionID != "wood_1" {
		t.Fatal("next job not started")
	}
}
func TestEveryProductionActionCanComplete(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, a := range Catalog.Actions {
		if a.Kind == "combat" || a.Kind == "boss" {
			continue
		}
		t.Run(a.ID, func(t *testing.T) {
			p := New("仙人", "seed", now)
			p.Stones = 1000000
			for id := range p.Skills {
				p.Skills[id] = Progress("1693774")
			}
			for _, id := range branchIDs {
				p.Branches[id] = Progress("1693774")
			}
			for id := range Catalog.Items {
				p.Inventory[id] = 100000
			}
			p.BossWins[a.Zone] = true
			j := Cmd{Type: "start", ActionID: a.ID, Count: 1}
			if a.Kind == "enhance" {
				p.Equipment = append(p.Equipment, Equipment{ID: "target", ItemID: fmt.Sprintf("weapon_sword_%d", a.Level)})
				j.TargetID = "target"
			}
			if err := Command(p, j, now); err != nil {
				t.Fatal(err)
			}
			d := p.Current.DurationMS
			Advance(p, now.Add(time.Duration(d)*time.Millisecond))
			if p.Current != nil {
				t.Fatalf("did not finish: %+v", p.Current)
			}
			if p.Skills[a.Skill].XP == "1693774" {
				t.Fatal("no experience")
			}
		})
	}
}
func TestOfflineCapCannotReplay(t *testing.T) {
	now := time.Unix(1000, 0)
	a := New("仙人", "seed", now)
	Command(a, Cmd{Type: "start", ActionID: "herb_1"}, now)
	b := Clone(a)
	Advance(a, now.Add(24*time.Hour))
	Advance(b, now.Add(8*time.Hour))
	if a.Inventory["herb"] != b.Inventory["herb"] {
		t.Fatal("not capped")
	}
	n := a.Inventory["herb"]
	Advance(a, now.Add(24*time.Hour))
	if a.Inventory["herb"] != n {
		t.Fatal("cap replay")
	}
}
func TestWeaponCompatibility(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	p.Equipment = append(p.Equipment, Equipment{ID: "sword", ItemID: "weapon_sword_1"}, Equipment{ID: "fire", ItemID: "weapon_fire_1"})
	p.Equipped["weapon"] = "sword"
	p.KnownTechniques = []string{"technique_sword_1", "technique_fire_1", "technique_arcane_1"}
	if err := Command(p, Cmd{Type: "loadout", IDs: []string{"technique_fire_1"}}, now); err == nil {
		t.Fatal("sword can use fire technique")
	}
	Command(p, Cmd{Type: "loadout", IDs: []string{"technique_sword_1"}}, now)
	if err := Command(p, Cmd{Type: "equip", TargetID: "fire"}, now); err != nil {
		t.Fatal(err)
	}
	if len(p.Loadout) != 0 {
		t.Fatal("old weapon technique retained")
	}
	if err := Command(p, Cmd{Type: "loadout", IDs: []string{"technique_fire_1", "technique_arcane_1"}}, now); err != nil {
		t.Fatal("wand should support own element plus general magic", err)
	}
}
func TestEncounterIgnoresIncompatiblePersistedTechniques(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	p.Loadout = []string{"technique_fire_80"}
	Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, now)
	Advance(p, now.Add(5*time.Second))
	if len(p.Current.Fight.Player.Actor.Attacks) != 0 {
		t.Fatal("persisted incompatible skill executed")
	}
}
func TestRoundRewardsShowActualGatherAndPersist(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, now)
	Advance(p, now.Add(6*time.Second))
	if len(p.RoundResults) != 1 {
		t.Fatal("missing round result")
	}
	r := p.RoundResults[0]
	if r.Items["herb"] != p.Inventory["herb"] || r.XP["herb"] != "5" || r.Outcome != "success" {
		t.Fatal(r)
	}
	q := Clone(p)
	if q.RoundResults[0].Items["herb"] != r.Items["herb"] {
		t.Fatal("round result not persisted")
	}
	Advance(q, p.Last)
	if len(q.RoundResults) != 1 {
		t.Fatal("duplicate result")
	}
}
func TestRoundRewardsIncludeEquipmentAndMeditation(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	p.Inventory["ore_1"] = 3
	Command(p, Cmd{Type: "start", ActionID: "craft_weapon_sword_1", Count: 1}, now)
	Advance(p, now.Add(6*time.Second))
	if p.RoundResults[0].Items["weapon_sword_1"] != 1 {
		t.Fatal("equipment reward missing")
	}
	p.BossWins["zone_1"] = true
	Command(p, Cmd{Type: "start", ActionID: "meditate_1", Count: 1}, p.Last)
	Advance(p, p.Last.Add(6*time.Second))
	r := p.RoundResults[0]
	if r.Cultivation != 2 || r.XP["dimension:physique"] != "6" {
		t.Fatal(r)
	}
}
func TestBattleRoundRewards(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, now)
	Advance(p, now.Add(20*time.Second))
	if len(p.RoundResults) != 1 {
		t.Fatal(p.RoundResults)
	}
	r := p.RoundResults[0]
	if r.Stones != 2 || r.XP["combat"] != "3" || r.XP["dimension:mind"] != "3" || r.XP["branch:sword"] != "3" {
		t.Fatal(r)
	}
}

func TestCurrentBattleEventsAreAuthoritativeAndBounded(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if err := Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(5*time.Second))
	if p.Current == nil || p.Current.Phase != "fighting" {
		t.Fatalf("fight did not start: %+v", p.Current)
	}
	Advance(p, p.Last.Add(time.Second))
	if p.Current == nil || p.Current.Phase != "fighting" || len(p.Current.BattleEvents) == 0 {
		t.Fatal("fight events missing")
	}
	if len(p.Current.BattleEvents) > 24 {
		t.Fatalf("fight events exceeded bound: %d", len(p.Current.BattleEvents))
	}
	q := Clone(p)
	if len(q.Current.BattleEvents) != len(p.Current.BattleEvents) {
		t.Fatal("fight events did not survive clone")
	}
}
func TestHerbalGatherCraftAndPotionConsumption(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	for _, id := range []string{"gather_herb_leaf_1", "gather_herb_root_1"} {
		if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
			t.Fatal(err)
		}
		Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "brew_herbal_potion_1", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	if p.Inventory["herbal_potion_1"] != 1 {
		t.Fatal("potion not crafted")
	}
	if err := Command(p, Cmd{Type: "consumable", Slot: "potion", ItemID: "herbal_potion_1"}, p.Last); err != nil {
		t.Fatal(err)
	}
	p.MP = 0
	Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, p.Last)
	Advance(p, p.Last.Add(6*time.Second))
	if p.Inventory["herbal_potion_1"] != 0 || !p.Current.PotionUsed || p.MP != 12 {
		t.Fatal("potion did not actually trigger", p.Inventory, p.MP)
	}
}
func TestHerbalSitesUseExistingGatheringGate(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if err := Command(p, Cmd{Type: "start", ActionID: "gather_herb_leaf_80"}, now); err == nil {
		t.Fatal("high level herb bypassed gate")
	}
	p.Skills["herb"] = Progress("1693774")
	if err := Command(p, Cmd{Type: "start", ActionID: "gather_herb_leaf_80", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(30*time.Second))
	if p.Inventory["herb_leaf_80"] != 1 {
		t.Fatal("high-tier output inflated")
	}
}
func TestGroupGatherOnlyOneLocalHerbEachRound(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	seen := map[string]bool{}
	for i := 0; i < 80; i++ {
		if err := Command(p, Cmd{Type: "start", ActionID: "herb_group_1", Count: 1}, p.Last); err != nil {
			t.Fatal(err)
		}
		Advance(p, p.Last.Add(8*time.Second))
		r := p.RoundResults[0]
		if len(r.Items) != 1 {
			t.Fatal("group gather must award exactly one kind", r)
		}
		for id, n := range r.Items {
			if !has(Catalog.HerbSites[0].Herbs, id) || n < 3 || n > 6 {
				t.Fatal(r)
			}
			seen[id] = true
		}
	}
	if len(seen) != 4 {
		t.Fatal("not all herbs reachable", seen)
	}
}
func TestGroupGatherOfflineMatchesOnline(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_group_1"}, now); err != nil {
		t.Fatal(err)
	}
	q := Clone(p)
	Advance(p, now.Add(time.Minute))
	for i := 1; i <= 60; i++ {
		Advance(q, now.Add(time.Duration(i)*time.Second))
	}
	for _, id := range Catalog.HerbSites[0].Herbs {
		if p.Inventory[id] != q.Inventory[id] {
			t.Fatal("random rewards changed with polling")
		}
	}
}
func TestProductionPlansPersistWithoutConsumingResources(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	if err := Command(p, Cmd{Type: "plan_save", ActionID: "alchemy_1", Count: 3}, now); err != nil {
		t.Fatal(err)
	}
	q := Clone(p)
	if q.ProductionPlans["alchemy_1"] != 3 || q.Stones != 20 || q.Current != nil {
		t.Fatal(q)
	}
	if err := Command(q, Cmd{Type: "plan_save", ActionID: "alchemy_1", Count: 5}, now); err != nil || q.ProductionPlans["alchemy_1"] != 5 {
		t.Fatal(err)
	}
	if Command(q, Cmd{Type: "plan_save", ActionID: "herb_1", Count: 1}, now) == nil {
		t.Fatal("gather is not a production recipe")
	}
	if Command(q, Cmd{Type: "plan_save", ActionID: "alchemy_1", Count: 0}, now) == nil {
		t.Fatal("infinite plan should be rejected")
	}
	Command(q, Cmd{Type: "plan_remove", ActionID: "alchemy_1"}, now)
	if len(q.ProductionPlans) != 0 {
		t.Fatal("not removed")
	}
}
func TestForestGatherProcessingAndToolCreation(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("仙人", "seed", now)
	for _, id := range []string{"wood_1", "gather_wood_soft_1", "gather_wood_resin_1", "ore_1", "saw_timber_board_1", "extract_timber_resin_1", "forest_tool_herb_1"} {
		if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
			t.Fatal(id, err)
		}
		Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	}
	if len(p.Equipment) != 1 || p.Equipment[0].ItemID != "tool_herb_1" {
		t.Fatal("forest material chain did not create tool")
	}
	if err := Command(p, Cmd{Type: "equip", TargetID: p.Equipment[0].ID}, p.Last); err != nil {
		t.Fatal(err)
	}
}

func TestMiningProcessingAndToolCreation(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	for _, id := range []string{"ore_1", "ore_1", "gather_ore_flux_1", "gather_ore_crystal_1", "wood_1", "smelt_ingot_1", "cut_crystal_1", "mine_tool_mining_1"} {
		if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
			t.Fatal(id, err)
		}
		Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	}
	if len(p.Equipment) != 1 || p.Equipment[0].ItemID != "tool_mining_1" {
		t.Fatal("mining chain did not create pickaxe")
	}
	if err := Command(p, Cmd{Type: "equip", TargetID: p.Equipment[0].ID}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "gather_ore_crystal_80", Count: 1}, p.Last); err == nil {
		t.Fatal("bypassed level gate")
	}
	p.Skills["mining"] = Progress("1693774")
	if err := Command(p, Cmd{Type: "start", ActionID: "gather_ore_crystal_80", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	if p.Inventory["ore_crystal_80"] != 1 {
		t.Fatal("high tier should award one crystal")
	}
}

func TestDeferMissingJobAllowsQueuedGatherAndResumesCraft(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	if err := Command(p, Cmd{Type: "enqueue", ActionID: "alchemy_1", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	Advance(p, p.Last.Add(time.Second))
	raw, _ := json.Marshal(p.Current)
	var status map[string]interface{}
	json.Unmarshal(raw, &status)
	if status["blocked_reason"] == nil || status["blocked_reason"] == "" {
		t.Fatal("missing pause reason")
	}
	if err := Command(p, Cmd{Type: "enqueue", ActionID: "herb_1", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "queue_defer"}, p.Last); err != nil {
		t.Fatal(err)
	}
	if p.Current == nil || p.Current.ActionID != "herb_1" || len(p.Queue) != 1 || p.Queue[0].ActionID != "alchemy_1" {
		t.Fatal("pause job not moved behind gather")
	}
	q := Clone(p)
	Advance(p, p.Last.Add(30*time.Second))
	for i := 0; i < 30; i++ {
		Advance(q, q.Last.Add(time.Second))
	}
	if p.Inventory["pill"] < 1 || p.Current != nil || len(p.Queue) != 0 || p.Inventory["pill"] != q.Inventory["pill"] || p.Rolls != q.Rolls {
		t.Fatal("gather/craft chain did not finish equivalently", p.Events)
	}
	if p.Stones != 18 {
		t.Fatal("craft cost charged incorrectly")
	}
}
func TestDeferRejectsWorkingOrSoleJobWithoutMutation(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, p.Last)
	Command(p, Cmd{Type: "enqueue", ActionID: "wood_1", Count: 1}, p.Last)
	before, _ := json.Marshal(p)
	if Command(p, Cmd{Type: "queue_defer"}, p.Last) == nil {
		t.Fatal("working job allowed to defer")
	}
	after, _ := json.Marshal(p)
	if string(before) != string(after) {
		t.Fatal("failed command mutated active job")
	}
	Command(p, Cmd{Type: "stop"}, p.Last)
	Command(p, Cmd{Type: "enqueue", ActionID: "alchemy_1", Count: 1}, p.Last)
	Advance(p, p.Last.Add(time.Second))
	before, _ = json.Marshal(p)
	if Command(p, Cmd{Type: "queue_defer"}, p.Last) == nil {
		t.Fatal("sole paused job allowed to defer")
	}
	after, _ = json.Marshal(p)
	if string(before) != string(after) {
		t.Fatal("failed command mutated paused job")
	}
}

func TestPastureGatherWeaveArmorAndFood(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	for _, id := range []string{"gather_beast_fiber_1", "gather_beast_fiber_1", "gather_beast_fiber_1", "weave_beast_cloth_1", "weave_beast_cloth_1", "herb_1", "pasture_armor_robe_1", "gather_beast_egg_1", "gather_herb_fruit_1", "pasture_food_1"} {
		if err := Command(p, Cmd{Type: "start", ActionID: id, Count: 1}, p.Last); err != nil {
			t.Fatal(id, err)
		}
		Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	}
	if len(p.Equipment) != 1 || p.Equipment[0].ItemID != "armor_robe_1" || p.Inventory["food_1"] < 1 {
		t.Fatal("pasture chains did not produce usable equipment and food")
	}
	if err := Command(p, Cmd{Type: "equip", TargetID: p.Equipment[0].ID}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "consumable", Slot: "food", ItemID: "food_1"}, p.Last); err != nil {
		t.Fatal(err)
	}
	if Command(p, Cmd{Type: "start", ActionID: "gather_beast_egg_80", Count: 1}, p.Last) == nil {
		t.Fatal("pasture gate bypassed")
	}
	p.Skills["beast"] = Progress("1693774")
	if err := Command(p, Cmd{Type: "start", ActionID: "gather_beast_egg_80", Count: 1}, p.Last); err != nil {
		t.Fatal(err)
	}
	Advance(p, p.Last.Add(time.Duration(p.Current.DurationMS)*time.Millisecond))
	if p.Inventory["beast_egg_80"] != 1 {
		t.Fatal("high tier output inflated")
	}
}

func TestQueueUpdatePreservesActiveProgressAndJobOrder(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 2}, p.Last)
	Command(p, Cmd{Type: "enqueue", ActionID: "alchemy_1", Count: 1}, p.Last)
	Command(p, Cmd{Type: "enqueue", ActionID: "wood_1", Count: 1}, p.Last)
	Advance(p, p.Last.Add(time.Second))
	before := Clone(p)
	if err := Command(p, Cmd{Type: "queue_update", Index: 0, Count: 5, SkipMissing: true}, p.Last); err != nil {
		t.Fatal(err)
	}
	if p.Current.RemainingMS != before.Current.RemainingMS || p.Stones != before.Stones || p.Queue[0].Count != 5 || !p.Queue[0].SkipMissing || p.Queue[0].ActionID != "alchemy_1" || p.Queue[1].ActionID != "wood_1" {
		t.Fatal("queue edit changed current progress or order")
	}
	q := Clone(p)
	if q.Queue[0].Count != 5 || !q.Queue[0].SkipMissing {
		t.Fatal("edit not persisted")
	}
	for _, cmd := range []Cmd{{Type: "queue_update", Index: -1, Count: 1}, {Type: "queue_update", Index: 3, Count: 1}, {Type: "queue_update", Index: 0, Count: -1}, {Type: "queue_update", Index: 0, Count: 100001}} {
		before, _ := json.Marshal(p)
		if Command(p, cmd, p.Last) == nil {
			t.Fatal("invalid edit accepted")
		}
		after, _ := json.Marshal(p)
		if string(before) != string(after) {
			t.Fatal("invalid edit mutated state")
		}
	}
	if err := Command(p, Cmd{Type: "queue_update", Index: 1, Count: 0}, p.Last); err != nil {
		t.Fatal("infinite count rejected", err)
	}
}

func TestQueueUpdateRejectsStaleEditor(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	Command(p, Cmd{Type: "enqueue", ActionID: "herb_1", Count: 1}, p.Last)
	old := p.Queue[0]
	Advance(p, p.Last.Add(time.Second))
	Command(p, Cmd{Type: "enqueue", ActionID: "wood_1", Count: 1}, p.Last)
	if Command(p, Cmd{Type: "queue_update", Index: 0, Count: 9, ExpectedJob: &old}, p.Last) == nil {
		t.Fatal("stale editor changed another task")
	}
	if p.Queue[0].Count != 1 || p.Queue[0].ActionID != "wood_1" {
		t.Fatal("stale update mutated queue")
	}
}

// Decode the HTTP command shape so the test also catches an ignored snapshot
// field, rather than relying only on a direct engine struct assignment.
func queueSnapshotCommand(t *testing.T, cmd Cmd, expected []Job) Cmd {
	t.Helper()
	raw, err := json.Marshal(struct {
		Cmd
		ExpectedQueue []Job `json:"expected_queue"`
	}{cmd, expected})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Cmd
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestQueueSnapshotRejectsOperationsAfterNaturalAdvance(t *testing.T) {
	for _, operation := range []string{"queue_remove", "queue_move", "queue_update"} {
		t.Run(operation, func(t *testing.T) {
			now := time.Unix(1000, 0)
			p := New("仙人", "seed", now)
			for _, c := range []Cmd{{Type: "start", ActionID: "herb_1", Count: 1}, {Type: "enqueue", ActionID: "wood_1", Count: 1}, {Type: "enqueue", ActionID: "ore_1", Count: 2}, {Type: "enqueue", ActionID: "beast_1", Count: 3}} {
				if err := Command(p, c, now); err != nil {
					t.Fatal(err)
				}
			}
			cmd := queueSnapshotCommand(t, Cmd{Type: operation, Index: 0, To: 1, Count: 9}, append([]Job{}, p.Queue...))
			expected := Clone(p)
			Advance(expected, now.Add(6*time.Second))
			if err := Command(p, cmd, now.Add(6*time.Second)); err == nil {
				t.Fatal("stale index operated on a different queued task")
			}
			want, _ := json.Marshal(expected)
			got, _ := json.Marshal(p)
			if string(got) != string(want) {
				t.Fatal("rejection changed the naturally advanced state")
			}
		})
	}
}

func TestQueueSnapshotProtectsMoveDestinationAndDuplicateJobs(t *testing.T) {
	for _, duplicate := range []bool{false, true} {
		t.Run(fmt.Sprint(duplicate), func(t *testing.T) {
			p := New("仙人", "seed", time.Unix(1000, 0))
			p.Queue = []Job{{ActionID: "wood_1", Count: 1}, {ActionID: "ore_1", Count: 1}, {ActionID: "beast_1", Count: 2}}
			if duplicate {
				p.Queue[1] = p.Queue[0]
			}
			cmd := queueSnapshotCommand(t, Cmd{Type: "queue_move", Index: 0, To: 1}, append([]Job{}, p.Queue...))
			if duplicate {
				p.Queue = p.Queue[1:]
			} else {
				p.Queue[1], p.Queue[2] = p.Queue[2], p.Queue[1]
			}
			// Keep a current infinite action so Advance doesn't consume a queued job.
			if err := Command(p, Cmd{Type: "start", ActionID: "herb_1"}, p.Last); err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(p)
			if err := Command(p, cmd, p.Last); err == nil {
				t.Fatal("changed destination or removed duplicate was not detected")
			}
			after, _ := json.Marshal(p)
			if string(before) != string(after) {
				t.Fatal("stale move mutated state")
			}
		})
	}
}

func TestQueueSnapshotAcceptsMatchingStateAndLegacyCommands(t *testing.T) {
	for _, guarded := range []bool{false, true} {
		for _, operation := range []string{"queue_remove", "queue_move", "queue_update"} {
			t.Run(fmt.Sprintf("%s/guarded=%v", operation, guarded), func(t *testing.T) {
				p := New("仙人", "seed", time.Unix(1000, 0))
				Command(p, Cmd{Type: "start", ActionID: "herb_1"}, p.Last)
				p.Queue = []Job{{ActionID: "wood_1", Count: 1}, {ActionID: "ore_1", Count: 2}}
				cmd := Cmd{Type: operation, Index: 0, To: 1, Count: 5, SkipMissing: true}
				if guarded {
					cmd = queueSnapshotCommand(t, cmd, p.Queue)
				}
				remaining, stones := p.Current.RemainingMS, p.Stones
				if err := Command(p, cmd, p.Last); err != nil {
					t.Fatal(err)
				}
				if p.Current.RemainingMS != remaining || p.Stones != stones {
					t.Fatal("queue operation restarted or charged the current job")
				}
				if operation == "queue_remove" && (len(p.Queue) != 1 || p.Queue[0].ActionID != "ore_1") || operation == "queue_move" && p.Queue[0].ActionID != "ore_1" || operation == "queue_update" && (p.Queue[0].Count != 5 || !p.Queue[0].SkipMissing) {
					t.Fatal("valid queue operation failed", p.Queue)
				}
			})
		}
	}
}

func TestPresetLimitAllowsUpdatingExistingConfiguration(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	for i := 0; i < 10; i++ {
		if err := Command(p, Cmd{Type: "preset_save", Name: fmt.Sprintf("配装%d", i)}, p.Last); err != nil {
			t.Fatal(err)
		}
	}
	p.Equipment = append(p.Equipment, Equipment{ID: "eq_test", ItemID: "weapon_sword_1"})
	if err := Command(p, Cmd{Type: "equip", TargetID: "eq_test"}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "preset_save", Name: "配装0"}, p.Last); err != nil {
		t.Fatal("full preset list must permit same-name replacement", err)
	}
	if len(p.Presets) != 10 || p.Presets["配装0"].Equipped["weapon"] != "eq_test" || len(p.Presets["配装1"].Equipped) != 0 || p.Stones != 20 {
		t.Fatal("replacement added a preset, changed another configuration or spent stones")
	}
	before, _ := json.Marshal(p)
	if err := Command(p, Cmd{Type: "preset_save", Name: "第十一套"}, p.Last); err == nil {
		t.Fatal("new preset bypassed ten-preset limit")
	}
	after, _ := json.Marshal(p)
	if string(before) != string(after) {
		t.Fatal("rejected new preset mutated state")
	}
	if err := Command(p, Cmd{Type: "unequip", Slot: "weapon"}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "preset_load", Name: "配装0"}, p.Last); err != nil || p.Equipped["weapon"] != "eq_test" {
		t.Fatal("updated preset was not loadable", err)
	}
}

func TestPresetRestoresBattleSuppliesAndResetsChangedTeaCharges(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	p.Consumables = map[string]string{
		"food": "food_1", "talisman": "talisman_1", "potion": "herbal_potion_1",
		"tea_speed": "tea_speed_1", "tea_xp": "tea_xp_1", "tea_yield": "tea_yield_1",
	}
	if err := Command(p, Cmd{Type: "preset_save", Name: "战斗常用"}, p.Last); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var restored State
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	p = &restored
	// Mutating the live map must not mutate the saved preset through an alias.
	p.Consumables["food"] = "food_10"
	p.Consumables["talisman"] = "talisman_10"
	p.Consumables["potion"] = "herbal_potion_10"
	p.Consumables["tea_speed"] = "tea_speed_10"
	p.Consumables["tea_xp"] = "tea_xp_1"
	p.Consumables["tea_yield"] = ""
	p.TeaCharges = map[string]int{"tea_speed": 7, "tea_xp": 6, "tea_yield": 5}
	if err := Command(p, Cmd{Type: "preset_load", Name: "战斗常用"}, p.Last); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"food": "food_1", "talisman": "talisman_1", "potion": "herbal_potion_1",
		"tea_speed": "tea_speed_1", "tea_xp": "tea_xp_1", "tea_yield": "tea_yield_1",
	}
	if !reflect.DeepEqual(p.Consumables, want) {
		t.Fatalf("loaded preset supplies = %#v, want %#v", p.Consumables, want)
	}
	if p.TeaCharges["tea_speed"] != 0 || p.TeaCharges["tea_yield"] != 0 || p.TeaCharges["tea_xp"] != 6 {
		t.Fatalf("tea charges after load = %#v; changed slots should reset, unchanged slot should retain charges", p.TeaCharges)
	}
}

func TestLegacyPresetKeepsCurrentBattleSupplies(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	p.Consumables = map[string]string{"food": "food_1", "tea_speed": "tea_speed_1"}
	p.Presets["旧配装"] = Preset{Branch: "sword"}
	if err := Command(p, Cmd{Type: "preset_load", Name: "旧配装"}, p.Last); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"food": "food_1", "tea_speed": "tea_speed_1"}
	if !reflect.DeepEqual(p.Consumables, want) {
		t.Fatalf("legacy preset changed current supplies = %#v, want %#v", p.Consumables, want)
	}
}

func TestFavoriteRecipesPersistWithoutStartingOrSpending(t *testing.T) {
	p := New("仙人", "seed", time.Unix(1000, 0))
	for i := 0; i < 2; i++ {
		if err := Command(p, Cmd{Type: "favorite_add", ActionID: "alchemy_1"}, p.Last); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := json.Marshal(Clone(p))
	var saved struct {
		Favorites []string `json:"favorite_recipes"`
	}
	json.Unmarshal(raw, &saved)
	if len(saved.Favorites) != 1 || saved.Favorites[0] != "alchemy_1" || p.Current != nil || p.Stones != 20 {
		t.Fatal("favorite duplicated, spent or failed persistence")
	}
	if Command(p, Cmd{Type: "favorite_add", ActionID: "herb_1"}, p.Last) == nil {
		t.Fatal("non recipe favorite accepted")
	}
	for _, a := range Catalog.Actions {
		if a.Kind == "craft" {
			Command(p, Cmd{Type: "favorite_add", ActionID: a.ID}, p.Last)
		}
	}
	raw, _ = json.Marshal(p)
	json.Unmarshal(raw, &saved)
	if len(saved.Favorites) != 24 {
		t.Fatal("favorite limit missing")
	}
	if err := Command(p, Cmd{Type: "favorite_remove", ActionID: "alchemy_1"}, p.Last); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "favorite_remove", ActionID: "alchemy_1"}, p.Last); err != nil {
		t.Fatal("remove should be idempotent")
	}
}
