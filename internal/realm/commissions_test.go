package realm

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func commissionCommand(kind, id, offer string) Cmd {
	var c Cmd
	json.Unmarshal([]byte(fmt.Sprintf(`{"type":%q,"commission_id":%q,"offer_id":%q}`, kind, id, offer)), &c)
	return c
}

func TestCommissionSlotsRechargeSequentiallyAndStaleIDsStayInvalid(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("补槽道友", "seed", now)
	ids := []string{commissionSlotID(t, p, 0), commissionSlotID(t, p, 1), commissionSlotID(t, p, 2)}
	for i, offer := range []string{"delivery_herb_1", "delivery_wood_1", "delivery_ore_1"} {
		if err := Command(p, commissionCommand("commission_accept", ids[i], offer), now); err != nil {
			t.Fatal(err)
		}
		if err := Command(p, commissionCommand("commission_abandon", ids[i], ""), now); err != nil {
			t.Fatal(err)
		}
	}
	Advance(p, now.Add(8*time.Hour-time.Millisecond))
	if commissionSlotID(t, p, 0) != "" {
		t.Fatal("slot refilled early")
	}
	Advance(p, now.Add(8*time.Hour))
	first := commissionSlotID(t, p, 0)
	if first == "" || first == ids[0] || commissionSlotID(t, p, 1) != "" {
		t.Fatal("must refill exactly one new slot")
	}
	Advance(p, now.Add(80*time.Hour))
	for i := 0; i < 3; i++ {
		if commissionSlotID(t, p, i) == "" {
			t.Fatal("long offline time must refill all slots")
		}
	}
	if err := Command(p, commissionCommand("commission_accept", ids[0], "delivery_herb_1"), now.Add(80*time.Hour)); err == nil {
		t.Fatal("stale accept targeted refilled slot")
	}
	if err := Command(p, commissionCommand("commission_accept", first, "delivery_herb_1"), now.Add(80*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, commissionCommand("commission_abandon", first, ""), now.Add(80*time.Hour)); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(80*time.Hour+time.Second))
	if commissionSlotID(t, p, 0) != "" {
		t.Fatal("full board banked excess recharge time")
	}
	Advance(p, now.Add(88*time.Hour))
	if commissionSlotID(t, p, 0) == "" {
		t.Fatal("new eight-hour window did not refill")
	}
}

func TestCommissionRewardOverflowIsAtomic(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("临界委托", "seed", now)
	id := commissionSlotID(t, p, 0)
	p.Inventory["herb"] = 24
	if err := Command(p, commissionCommand("commission_accept", id, "delivery_herb_1"), now); err != nil {
		t.Fatal(err)
	}
	p.Cultivation = math.MaxInt64
	before := Clone(p)
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("overflow consumed inventory or claim", err)
	}
}

func commissionSlotID(t *testing.T, p *State, index int) string {
	t.Helper()
	raw, _ := json.Marshal(p)
	var snapshot struct {
		Board *struct {
			Slots []struct {
				ID string `json:"id"`
			} `json:"slots"`
		} `json:"commission_board"`
	}
	json.Unmarshal(raw, &snapshot)
	if snapshot.Board == nil || len(snapshot.Board.Slots) != 3 {
		t.Fatal("new and legacy players must have three commission slots")
	}
	return snapshot.Board.Slots[index].ID
}

func TestCommissionDeliveryConsumesOnlyAtClaimAndRejectsReplay(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("委托道友", "seed", now)
	id := commissionSlotID(t, p, 0)
	p.Inventory["herb"] = 23
	if err := Command(p, commissionCommand("commission_accept", id, "delivery_herb_1"), now); err != nil {
		t.Fatal(err)
	}
	if p.Inventory["herb"] != 23 {
		t.Fatal("accept consumed inventory")
	}
	before := Clone(p)
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("incomplete delivery mutated state", err)
	}
	p.Inventory["herb"]++
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err != nil {
		t.Fatal(err)
	}
	if p.Inventory["herb"] != 0 || p.Cultivation != 2 || p.Stones != 20 {
		t.Fatal("incorrect delivery reward", p)
	}
	before = Clone(p)
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("replay must not consume or reward again", err)
	}
}

func TestCommissionChoiceValidationDoesNotInterruptAction(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("自选委托", "seed", now)
	if err := Command(p, Cmd{Type: "start", ActionID: "herb_1", Count: 10}, now); err != nil {
		t.Fatal(err)
	}
	id := commissionSlotID(t, p, 0)
	for _, offer := range []string{"unknown", "delivery_herb_80", "delivery_alchemy_10"} {
		before := Clone(p)
		if err := Command(p, commissionCommand("commission_accept", id, offer), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
			t.Fatal("invalid/unavailable offer accepted", offer, err)
		}
	}
	current := Clone(p).Current
	if err := Command(p, commissionCommand("commission_accept", id, "hunt_80"), now); err != nil {
		t.Fatal("combat must have no level gate", err)
	}
	if !reflect.DeepEqual(current, Clone(p).Current) {
		t.Fatal("commission interrupted action")
	}
	second := commissionSlotID(t, p, 1)
	if err := Command(p, commissionCommand("commission_accept", second, "hunt_80"), now); err == nil {
		t.Fatal("duplicate active template accepted")
	}
	if err := Command(p, commissionCommand("commission_abandon", id, ""), now); err != nil || p.Cultivation != 0 {
		t.Fatal("abandon must not grant rewards", err)
	}
}

func TestCommissionHuntsUseAcceptanceBaselineAndOnlyNormalWins(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("讨伐道友", "seed", now)
	p.WinProgress["zone_1"] = 999
	p.CombatWins = map[string]int64{"combat_1_1": 40, "combat_1_2": 10, "combat_80_1": 99}
	id := commissionSlotID(t, p, 0)
	if err := Command(p, commissionCommand("commission_accept", id, "hunt_1"), now); err != nil {
		t.Fatal(err)
	}
	if got := CommissionStatuses(p).Slots[0]; got.Progress != 0 || got.Ready {
		t.Fatal("historical wins counted", got)
	}
	p.CombatWins["combat_1_1"] += 4
	p.CombatWins["combat_1_2"] += 5
	p.CombatWins["combat_80_1"] += 99
	p.CombatWins["boss_1"] = 999
	if got := CommissionStatuses(p).Slots[0]; got.Progress != 9 || got.Ready {
		t.Fatal("wrong zone or boss counted", got)
	}
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err == nil {
		t.Fatal("nine wins paid reward")
	}
	p.CombatWins["combat_1_4"] = 1
	raw, _ := json.Marshal(p)
	var loaded State
	json.Unmarshal(raw, &loaded)
	if got := CommissionStatuses(&loaded).Slots[0]; got.Progress != 10 || !got.Ready {
		t.Fatal("accepted progress lost on restart", got)
	}
	if err := Command(&loaded, commissionCommand("commission_claim", id, ""), now.Add(100*24*time.Hour)); err != nil || loaded.Cultivation != 6 {
		t.Fatal("non-expiring hunt did not finish", err)
	}
}

func TestCommissionCombatCounterUsesRealVictoriesAndExcludesBoss(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("战斗计数", "seed", now)
	for _, id := range dimensions {
		p.Dimensions[id] = Progress("99999999")
	}
	Refresh(p)
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	if err := Command(p, Cmd{Type: "start", ActionID: "combat_1_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	Advance(p, now)
	if p.CombatWins["combat_1_1"] != 1 {
		t.Fatal("real normal win did not count", p.CombatWins, p.Events)
	}
	p.WinProgress["zone_1"] = 10
	if err := Command(p, Cmd{Type: "start", ActionID: "boss_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	Advance(p, now)
	if !p.BossWins["zone_1"] || p.CombatWins["boss_1"] != 0 || p.CombatWins["combat_1_1"] != 1 {
		t.Fatal("boss polluted counter", p.CombatWins, p.Events)
	}
	q := New("失败计数", "seed", now)
	if err := Command(q, Cmd{Type: "start", ActionID: "combat_80_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	Advance(q, now.Add(time.Minute))
	if q.Deaths < 1 || q.CombatWins["combat_80_1"] != 0 {
		t.Fatal("failed combat must not count", q.Deaths, q.CombatWins)
	}
}

func TestCommissionLegacyInitializationAndReputationTitles(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("旧档委托", "seed", now)
	p.CommissionBoard = nil
	p.CombatWins = nil
	Advance(p, now)
	commissionSlotID(t, p, 2)
	for _, test := range []struct {
		rep   int64
		title string
		next  int64
	}{{0, "初入山门", 10}, {10, "宗门新秀", 50}, {50, "山门执事", 150}, {150, "云游护法", 500}, {500, "仙门砥柱", 0}} {
		p.CommissionBoard.Reputation = test.rep
		got := CommissionStatuses(p)
		if got.Title != test.title || got.NextGoal != test.next {
			t.Fatal("title threshold", got, test)
		}
	}
	p.CommissionBoard.Reputation = math.MaxInt64
	p.Inventory["pill"] = 6
	id := commissionSlotID(t, p, 0)
	if err := Command(p, commissionCommand("commission_accept", id, "delivery_alchemy_1"), now); err != nil {
		t.Fatal(err)
	}
	before := Clone(p)
	if err := Command(p, commissionCommand("commission_claim", id, ""), now); err == nil || !reflect.DeepEqual(before, Clone(p)) {
		t.Fatal("reputation overflow must be atomic", err)
	}
}

func TestCommissionThirtyDayMaximumRewardSimulation(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("三十日委托", "seed", now)
	p.CombatWins = map[string]int64{}
	completed := 0
	for hour := 0; hour <= 30*24; hour += 8 {
		at := now.Add(time.Duration(hour) * time.Hour)
		Advance(p, at)
		for _, slot := range p.CommissionBoard.Slots {
			if slot.ID == "" {
				continue
			}
			if err := Command(p, commissionCommand("commission_accept", slot.ID, "hunt_80"), at); err != nil {
				t.Fatal(err)
			}
			p.CombatWins["combat_80_1"] += 10
			if err := Command(p, commissionCommand("commission_claim", slot.ID, ""), at); err != nil {
				t.Fatal(err)
			}
			completed++
		}
	}
	if completed != 93 || p.Cultivation != 44640 || p.CommissionBoard.Reputation != 1953 || p.Stones != 20 {
		t.Fatal("thirty-day bound changed", completed, p.Cultivation, p.CommissionBoard.Reputation)
	}
}

func TestCommissionHuntCompletesThroughActualOfflineBattles(t *testing.T) {
	now := time.Unix(1000, 0)
	p := New("离线讨伐", "seed", now)
	for _, id := range dimensions {
		p.Dimensions[id] = Progress("99999999")
	}
	Refresh(p)
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	id := commissionSlotID(t, p, 0)
	if err := Command(p, commissionCommand("commission_accept", id, "hunt_1"), now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "start", ActionID: "combat_1_2", Count: 10}, now); err != nil {
		t.Fatal(err)
	}
	Advance(p, now.Add(time.Hour))
	if got := CommissionStatuses(p).Slots[0]; got.Progress != 10 || !got.Ready || p.CombatWins["combat_1_2"] != 10 {
		t.Fatal("offline victories not counted exactly", got, p.Events)
	}
	before := p.Cultivation
	if err := Command(p, commissionCommand("commission_claim", id, ""), now.Add(time.Hour)); err != nil || p.Cultivation != before+6 {
		t.Fatal("offline hunt claim failed", err)
	}
}
