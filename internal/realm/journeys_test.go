package realm

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func journeyClaim(id string) Cmd {
	var cmd Cmd
	if err := json.Unmarshal([]byte(fmt.Sprintf(`{"type":"journey_claim","journey_id":%q}`, id)), &cmd); err != nil {
		panic(err)
	}
	return cmd
}

func TestJourneyGatherCountsOnlySuccessfulSameTierActions(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("采集道友", "seed", now)
	p.Completed = map[string]int{"herb_1": 11, "wood_1": 8, "herb_10": 999, "alchemy_1": 999}
	p.Inventory["herb"] = 999
	if err := Command(p, journeyClaim("gather_1"), now); err == nil || p.Stones != 20 || p.Cultivation != 0 {
		t.Fatal("nineteen matching rounds, other tiers and inventory must not qualify", err, p)
	}
	p.Completed["ore_1"] = 1
	if err := Command(p, journeyClaim("gather_1"), now); err != nil {
		t.Fatal("twenty rounds across matching gather actions must qualify", err)
	}
	if p.Stones != 30 || p.Cultivation != 5 || p.Inventory["herb"] != 999 {
		t.Fatal("claim must grant only configured currency rewards", p)
	}
}

func TestJourneyCraftDoesNotCountGatheringOrFailedAttempts(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("制作道友", "seed", now)
	p.Completed = map[string]int{"talisman_1": 5, "cooking_1": 4, "herb_1": 999, "point_1": 999}
	p.Mastery["cooking_1"] = 999999
	if err := Command(p, journeyClaim("craft_1"), now); err == nil {
		t.Fatal("gathering, point and time spent must not substitute for successful crafts")
	}
	p.Completed["cooking_1"]++
	if err := Command(p, journeyClaim("craft_1"), now); err != nil || p.Stones != 35 || p.Cultivation != 10 {
		t.Fatal("same tier crafting successes must combine", err, p)
	}
}

func TestJourneyAllTiersRewardExactlyOnceWithoutPriorClaims(t *testing.T) {
	stones := map[string][]int64{"gather": {10, 25, 50, 100, 200, 400, 800}, "craft": {15, 40, 80, 160, 320, 640, 1280}, "boss": {30, 75, 150, 300, 600, 1200, 2400}}
	cultivation := []int64{5, 20, 60, 160, 400, 1000, 2400}
	for _, route := range []string{"gather", "craft", "boss"} {
		for i, level := range []int{1, 10, 20, 35, 50, 65, 80} {
			t.Run(fmt.Sprintf("%s_%d", route, level), func(t *testing.T) {
				now := time.Unix(1000, 0)
				p := New("历程道友", "seed", now)
				p.Completed[fmt.Sprintf("herb_%d", level)] = 20
				p.Completed[fmt.Sprintf("alchemy_%d", level)] = 10
				p.BossWins[fmt.Sprintf("zone_%d", level)] = true
				id := fmt.Sprintf("%s_%d", route, level)
				if err := Command(p, journeyClaim(id), now); err != nil {
					t.Fatal("legacy progress should count without lower-tier claims", err)
				}
				multiplier := map[string]int64{"gather": 1, "craft": 2, "boss": 3}[route]
				if p.Stones != 20+stones[route][i] || p.Cultivation != cultivation[i]*multiplier {
					t.Fatal("incorrect one-time reward", p.Stones, p.Cultivation)
				}
				raw, _ := json.Marshal(p)
				var loaded State
				if err := json.Unmarshal(raw, &loaded); err != nil {
					t.Fatal(err)
				}
				before := Clone(&loaded)
				if err := Command(&loaded, journeyClaim(id), now); err == nil || !reflect.DeepEqual(before, &loaded) {
					t.Fatal("serialized claimed journeys must reject replays without mutations", err)
				}
			})
		}
	}
}

func TestJourneyInvalidClaimsDoNotMutateState(t *testing.T) {
	for _, id := range []string{"", "unknown", "gather_1", "craft_1", "boss_1"} {
		t.Run(id, func(t *testing.T) {
			now := time.Unix(1000, 0)
			p := New("历程道友", "seed", now)
			p.WinProgress["zone_1"] = 10
			before := Clone(p)
			if err := Command(p, journeyClaim(id), now); err == nil || !reflect.DeepEqual(before, p) {
				t.Fatal("invalid or incomplete claim changed state", id, err)
			}
		})
	}
}

func TestJourneyClaimPreservesCurrentActionAndRejectsOverflow(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("历程道友", "seed", now)
	p.Completed["herb_1"] = 20
	if err := Command(p, Cmd{Type: "start", ActionID: "wood_1", Count: 5}, now); err != nil {
		t.Fatal(err)
	}
	current := Clone(p).Current
	if err := Command(p, journeyClaim("gather_1"), now); err != nil || !reflect.DeepEqual(Clone(p).Current, current) {
		t.Fatal("claim interrupted existing action", err)
	}
	for _, overflowStones := range []bool{false, true} {
		q := New("临界道友", "seed", now)
		q.Completed["herb_1"] = 20
		if overflowStones {
			q.Stones = math.MaxInt64
		} else {
			q.Cultivation = math.MaxInt64
		}
		before := Clone(q)
		if err := Command(q, journeyClaim("gather_1"), now); err == nil || !reflect.DeepEqual(before, q) {
			t.Fatal("overflow must reject entire reward and leave journey unclaimed", err)
		}
	}
}

func TestJourneyStatusesCapProgressAndKeepClaimsIndependent(t *testing.T) {
	p := New("历程道友", "seed", time.Unix(1000, 0))
	p.Completed["herb_1"] = math.MaxInt
	p.Completed["wood_1"] = math.MaxInt
	p.Completed["alchemy_10"] = 4
	p.Completed["talisman_10"] = 3
	p.Completed["alchemy_1"] = -7
	p.BossWins["zone_20"] = true
	p.JourneyClaims = map[string]bool{"gather_1": true}
	statuses := JourneyStatuses(p)
	for id, want := range map[string]JourneyStatus{
		"gather_1":  {Progress: 20, Claimed: true},
		"gather_10": {},
		"craft_1":   {},
		"craft_10":  {Progress: 7},
		"boss_20":   {Progress: 1, Ready: true},
		"boss_80":   {},
	} {
		if statuses[id] != want {
			t.Errorf("%s: got %+v, want %+v", id, statuses[id], want)
		}
	}
	if len(statuses) != 21 {
		t.Fatal("snapshot must include unstarted journeys", len(statuses))
	}
}
