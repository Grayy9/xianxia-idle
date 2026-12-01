package realm

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
	"xianxia-idle/internal/action"
)

func actionPlayer(t *testing.T) (*State, time.Time) {
	t.Helper()
	now := time.Unix(1000, 0)
	p := New("横版测试", "seed", now)
	if err := Command(p, Cmd{Type: "expedition_start", Level: 1}, now); err != nil {
		t.Fatal(err)
	}
	return p, now
}
func TestExpeditionClockReplayAndOfflineFreeze(t *testing.T) {
	p, now := actionPlayer(t)
	r := p.Expedition.Run
	in := action.Input{RunID: r.ID, Seq: 1, Steps: 2, Move: 1}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now); err == nil {
		t.Fatal("advanced without real time")
	}
	now = now.Add(100 * time.Millisecond)
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now); err != nil {
		t.Fatal(err)
	}
	if r.Tick != 2 || r.Player.X != 146 {
		t.Fatal("wrong movement", r.Tick, r.Player.X)
	}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now.Add(time.Second)); err == nil {
		t.Fatal("accepted replay")
	}
	before := Clone(p)
	Advance(p, now.Add(24*time.Hour))
	if !reflect.DeepEqual(p.Expedition.Run, before.Expedition.Run) || p.HP != before.HP {
		t.Fatal("offline advanced action or healed outside")
	}
	in.Seq++
	in.Steps = 5
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if r.Tick != 7 {
		t.Fatal("offline catchup not capped", r.Tick)
	}
}
func TestExpeditionLocksPausesAndRestores(t *testing.T) {
	p, now := actionPlayer(t)
	for _, c := range []Cmd{{Type: "start", ActionID: "herb_1", Count: 1}, {Type: "equip"}, {Type: "expedition_start", Level: 1}, {Type: "trial_start", TrialID: "trial_1"}} {
		if err := Command(p, c, now); err == nil {
			t.Fatal("accepted camp mutation", c)
		}
	}
	id := p.Expedition.Run.ID
	if err := Command(p, Cmd{Type: "expedition_pause", RunID: id}, now); err != nil {
		t.Fatal(err)
	}
	in := action.Input{RunID: id, Seq: 1, Steps: 1, Attack: true}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now.Add(time.Hour)); err == nil {
		t.Fatal("paused input accepted")
	}
	b, _ := json.Marshal(p)
	var q State
	json.Unmarshal(b, &q)
	if err := Command(&q, Cmd{Type: "expedition_resume", RunID: id}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := Command(&q, Cmd{Type: "expedition_input", ActionInput: &in}, now.Add(time.Hour+50*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if q.Expedition.Run.Tick != 1 {
		t.Fatal("resume caught up pause")
	}
	if err := Command(&q, Cmd{Type: "expedition_leave", RunID: "wrong"}, now); err == nil {
		t.Fatal("old tab left another run")
	}
}
func forceRoomEnd(t *testing.T, p *State, now *time.Time) {
	t.Helper()
	r := p.Expedition.Run
	for i := range r.Enemies {
		r.Enemies[i].HP = 0
	}
	r.Player.X = 1850
	*now = now.Add(50 * time.Millisecond)
	in := action.Input{RunID: r.ID, Seq: r.Seq + 1, Steps: 1}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, *now); err != nil {
		t.Fatal(err)
	}
}
func TestExpeditionClearRewardsExactlyOnceWithoutOrdinaryProgress(t *testing.T) {
	p, now := actionPlayer(t)
	hp, mp := p.HP, p.MP
	for room := 1; room <= 5; room++ {
		forceRoomEnd(t, p, &now)
		if room < 5 {
			r := p.Expedition.Run
			if err := Command(p, Cmd{Type: "expedition_choose", RunID: r.ID, Room: room, Blessing: r.Offers[0], Route: "steady"}, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	r := p.Expedition.Run
	if r.Phase != "cleared" || !r.Settled || p.Stones != 30 || p.Cultivation != 5 || p.ExpeditionClears != 1 {
		t.Fatal("wrong settlement", p.Stones, p.Cultivation, r)
	}
	if len(p.BossWins) != 0 || len(p.CombatWins) != 0 || len(p.Completed) != 0 || p.HP != hp || p.MP != mp {
		t.Fatal("polluted ordinary progress or camp resources")
	}
	if err := settleExpedition(p); err != nil {
		t.Fatal(err)
	}
	if p.Stones != 30 || p.ExpeditionClears != 1 {
		t.Fatal("paid twice")
	}
	old := r.ID
	if err := Command(p, Cmd{Type: "expedition_start", Level: 1}, now); err != nil {
		t.Fatal(err)
	}
	if p.Expedition.Run.ID == old {
		t.Fatal("reused run ID")
	}
}
func TestExpeditionOverflowDoesNotPartiallySettle(t *testing.T) {
	p, now := actionPlayer(t)
	p.Stones = math.MaxInt64
	r := p.Expedition.Run
	r.Room = 5
	r.Phase = "cleared"
	if err := settleExpedition(p); err == nil {
		t.Fatal("overflow accepted")
	}
	if r.Settled || p.Cultivation != 0 || p.ExpeditionClears != 0 {
		t.Fatal("partially paid")
	}
	_ = now
}
func TestExpeditionDeathAndAbandonAreFinal(t *testing.T) {
	p, now := actionPlayer(t)
	r := p.Expedition.Run
	r.Player.HP = 1
	r.Player.X = 120
	r.Enemies[0].X = 180
	r.Enemies[0].Windup = 1
	r.Enemies[0].Facing = -1
	r.Enemies[0].Ranged = false
	now = now.Add(50 * time.Millisecond)
	in := action.Input{RunID: r.ID, Seq: 1, Steps: 1}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now); err != nil {
		t.Fatal(err)
	}
	if r.Phase != "defeated" || p.Deaths != 1 || p.Stones != 20 {
		t.Fatal("wrong defeat", r, p.Deaths)
	}
	if err := settleExpedition(p); err != nil || p.Deaths != 1 {
		t.Fatal("duplicate death")
	}
	if err := Command(p, Cmd{Type: "expedition_start", Level: 1}, now); err != nil {
		t.Fatal(err)
	}
	if err := Command(p, Cmd{Type: "expedition_leave", RunID: p.Expedition.Run.ID}, now); err != nil {
		t.Fatal(err)
	}
	if p.Expedition.Run.Phase != "abandoned" || !p.Expedition.Run.Settled || p.Stones != 20 {
		t.Fatal("wrong leave")
	}
}
