package realm

import (
	"encoding/json"
	"fmt"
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
