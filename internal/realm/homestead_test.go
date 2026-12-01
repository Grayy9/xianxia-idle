package realm

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"
)

func homeCommand(kind, id string, rank int) Cmd {
	var c Cmd
	json.Unmarshal([]byte(fmt.Sprintf(`{"type":%q,"facility_id":%q,"expected_rank":%d}`, kind, id, rank)), &c)
	return c
}

func homeBuilder(now time.Time) *State {
	p := New("营造道友", "home-seed", now)
	p.Stones = 5000
	for _, skill := range []string{"herb", "wood", "mining", "beast"} {
		p.Skills[skill] = Progress("1000000")
	}
	for _, id := range []string{"herb", "herb_10", "herb_20", "wood_1", "wood_10", "wood_20", "ore_1", "ore_10", "ore_20", "beast_1", "beast_10", "beast_20"} {
		p.Inventory[id] = 1000
	}
	return p
}

func TestHomesteadUpgradeMergesCostsAndRejectsStaleRank(t *testing.T) {
	now := time.Unix(1000, 0)
	p := homeBuilder(now)
	if err := Command(p, homeCommand("homestead_upgrade", "wood", 0), now); err != nil {
		t.Fatal(err)
	}
	if p.Stones != 4980 || p.Inventory["wood_1"] != 964 || p.Inventory["ore_1"] != 992 {
		t.Fatal("same material costs were not merged", p.Stones, p.Inventory)
	}
	before := Clone(p)
	if err := Command(p, homeCommand("homestead_upgrade", "wood", 0), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("stale upgrade spent twice", err)
	}
	for rank := 1; rank < 3; rank++ {
		if err := Command(p, homeCommand("homestead_upgrade", "wood", rank), now); err != nil {
			t.Fatal(err)
		}
	}
	if p.Stones != 4580 || p.Inventory["wood_10"] != 972 || p.Inventory["ore_10"] != 994 || p.Inventory["wood_20"] != 980 || p.Inventory["ore_20"] != 996 {
		t.Fatal("incorrect tier costs", p.Inventory, p.Stones)
	}
	before = Clone(p)
	if err := Command(p, homeCommand("homestead_upgrade", "wood", 3), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("max rank spent resources", err)
	}
}

func TestHomesteadUpgradeValidationIsAtomic(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, tc := range []string{"unknown", "no_stones", "no_material", "low_skill", "busy", "queued", "missing_rank"} {
		t.Run(tc, func(t *testing.T) {
			p := homeBuilder(now)
			cmd := homeCommand("homestead_upgrade", "herb", 0)
			switch tc {
			case "unknown":
				cmd = homeCommand("homestead_upgrade", "invalid", 0)
			case "no_stones":
				p.Stones = 19
			case "no_material":
				p.Inventory["ore_1"] = 7
			case "low_skill":
				if err := Command(p, cmd, now); err != nil {
					t.Fatal(err)
				}
				p.Skills["herb"] = Progress("0")
				cmd = homeCommand("homestead_upgrade", "herb", 1)
			case "busy":
				if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, now); err != nil {
					t.Fatal(err)
				}
			case "queued":
				p.Queue = []Job{{ActionID: "wood_1", Count: 1}}
			case "missing_rank":
				var raw Cmd
				json.Unmarshal([]byte(`{"type":"homestead_upgrade","facility_id":"herb"}`), &raw)
				cmd = raw
			}
			before := Clone(p)
			if err := Command(p, cmd, now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
				t.Fatal("invalid upgrade mutated state", tc, err)
			}
		})
	}
}

func TestHomesteadFocusIsExclusiveAndCannotChangeLiveWork(t *testing.T) {
	now := time.Unix(1000, 0)
	p := homeBuilder(now)
	for _, id := range []string{"herb", "wood"} {
		if err := Command(p, homeCommand("homestead_upgrade", id, 0), now); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"herb", "wood"} {
		if err := Command(p, homeCommand("homestead_focus", id, 0), now); err != nil {
			t.Fatal(err)
		}
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "wood_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	if p.Remainders["round_xp"] != .05 {
		t.Fatal("new focus did not replace old one", p.Remainders)
	}
	for _, id := range []string{"herb", ""} {
		before := Clone(p)
		if err := Command(p, homeCommand("homestead_focus", id, 0), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("changed focus during a round", err)
		}
	}
	if err := Command(p, Cmd{Type: "stop"}, now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, homeCommand("homestead_focus", "", 0), now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "wood_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	if p.Remainders["round_xp"] != 0 {
		t.Fatal("disabled focus still granted XP")
	}
}

func TestHomesteadRealGatherXPDoesNotChangeYieldAndRestoresOffline(t *testing.T) {
	now := time.Unix(1000, 0)
	p := homeBuilder(now)
	for rank := 0; rank < 3; rank++ {
		if err := Command(p, homeCommand("homestead_upgrade", "herb", rank), now); err != nil {
			t.Fatal(err)
		}
	}
	if err := Command(p, homeCommand("homestead_focus", "herb", 0), now); err != nil {
		t.Fatal(err)
	}
	p.Skills["herb"] = Progress("0")
	baseline := Clone(p)
	if err := Command(baseline, homeCommand("homestead_focus", "", 0), now); err != nil {
		t.Fatal(err)
	}
	config := maps.Clone(p.Consumables)
	for _, state := range []*State{p, baseline} {
		if err := Command(state, Cmd{Type: "start", ActionID: "herb_1", Count: 20}, now); err != nil {
			t.Fatal(err)
		}
	}
	Advance(p, now.Add(7*time.Second))
	restored := Clone(p)
	Advance(p, now.Add(time.Hour))
	Advance(baseline, now.Add(time.Hour))
	for second := 8; second <= 3600; second++ {
		Advance(restored, now.Add(time.Duration(second)*time.Second))
	}
	if p.Skills["herb"].XP != "115" || baseline.Skills["herb"].XP != "100" {
		t.Fatal("fractional XP bonus lost", p.Skills["herb"], baseline.Skills["herb"])
	}
	if !reflect.DeepEqual(p.Inventory, baseline.Inventory) || p.Completed["herb_1"] != 20 || !reflect.DeepEqual(p.Dimensions, baseline.Dimensions) || !reflect.DeepEqual(config, p.Consumables) {
		t.Fatal("study changed outputs or unrelated progress")
	}
	if !reflect.DeepEqual(Clone(p), Clone(restored)) {
		t.Fatal("study differed after JSON/offline resume")
	}
}

func TestHomesteadTeaAddsToBaseXPAndDoesNotBoostOtherActions(t *testing.T) {
	now := time.Unix(1000, 0)
	p := homeBuilder(now)
	for rank := 0; rank < 3; rank++ {
		if err := Command(p, homeCommand("homestead_upgrade", "herb", rank), now); err != nil {
			t.Fatal(err)
		}
	}
	if err := Command(p, homeCommand("homestead_focus", "herb", 0), now); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"wood_1", "alchemy_1", "point_1", "combat_1_1"} {
		q := Clone(p)
		if err := Command(q, Cmd{Type: "start", ActionID: action, Count: 1}, now); err != nil {
			t.Fatal(err)
		}
		if q.Remainders["round_xp"] != 0 {
			t.Fatal("study boosted another activity", action, q.Remainders)
		}
	}
	p.Skills["herb"] = Progress("0")
	p.Inventory["tea_xp_1"] = 1
	p.Consumables["tea_xp"] = "tea_xp_1"
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 10}, now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(time.Hour))
	if p.Skills["herb"].XP != "59" || p.Inventory["tea_xp_1"] != 0 || p.TeaCharges["tea_xp"] != 90 {
		t.Fatal("study and tea must add to base XP", p.Skills["herb"], p.TeaCharges)
	}
}

func TestHomesteadCancelledGatherDoesNotGrantExperience(t *testing.T) {
	now := time.Unix(1000, 0)
	p := homeBuilder(now)
	if err := Command(p, homeCommand("homestead_upgrade", "herb", 0), now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, homeCommand("homestead_focus", "herb", 0), now); err != nil {
		t.Fatal(err)
	}
	xp := p.Skills["herb"].XP
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "stop"}, now); err != nil {
		t.Fatal(err)
	}
	if p.Skills["herb"].XP != xp || p.Completed["herb_1"] != 0 {
		t.Fatal("cancelled study granted XP")
	}
}
