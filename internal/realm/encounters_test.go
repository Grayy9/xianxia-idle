package realm

import (
	"encoding/json"
	"testing"
	"time"
	"xianxia-idle/internal/action"
)

func openShop(t *testing.T) (*State, time.Time) {
	t.Helper()
	p, now := actionPlayer(t)
	r := p.Expedition.Run
	r.Landmark = &action.Landmark{ID: r.ID + ":1", X: 1050, Kind: "shop", Offers: []action.Offer{{ID: "spirit", Title: "聚灵珠", Cost: 6}}}
	r.Player.X = 1050
	r.Enemies = nil
	r.Echoes = 6
	now = now.Add(50 * time.Millisecond)
	in := action.Input{RunID: r.ID, Seq: 1, Steps: 1, Interact: true}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now); err != nil {
		t.Fatal(err)
	}
	return p, now
}
func TestEncounterStaysActiveUnsettledAndOfflineFrozen(t *testing.T) {
	p, now := openShop(t)
	r := p.Expedition.Run
	if r.Phase != "encounter" || r.Settled || !ExpeditionActive(p) {
		t.Fatal("encounter was treated as completed", r.Phase, r.Settled)
	}
	for _, c := range []Cmd{{Type: "equip"}, {Type: "start", ActionID: "herb_1", Count: 1}, {Type: "expedition_start", Level: 1}, {Type: "trial_start", TrialID: "trial_1"}} {
		if err := Command(p, c, now); err == nil {
			t.Fatal("encounter unlocked camp mutation", c.Type)
		}
	}
	Advance(p, now.Add(time.Hour))
	if r.Tick != 1 || r.Settled || p.Stones != 20 {
		t.Fatal("offline advanced encounter")
	}
	if err := Command(p, Cmd{Type: "expedition_pause", RunID: r.ID}, now); err != nil {
		t.Fatal("could not pause encounter", err)
	}
}
func TestEncounterChoiceChecksRunRoomIDAndCannotRepeat(t *testing.T) {
	p, now := openShop(t)
	r := p.Expedition.Run
	good := Cmd{Type: "expedition_encounter", RunID: r.ID, Room: 1, EncounterID: r.Landmark.ID, OptionID: "spirit"}
	for i := range 5 {
		bad := good
		switch i {
		case 0:
			bad.RunID = "old"
		case 1:
			bad.Room = 2
		case 2:
			bad.EncounterID = "old"
		case 3:
			bad.OptionID = "fake"
		case 4:
			r.Echoes = 5
		}
		before, _ := json.Marshal(p.Expedition)
		if err := Command(p, bad, now); err == nil {
			t.Fatal("accepted invalid encounter", i)
		}
		after, _ := json.Marshal(p.Expedition)
		if string(before) != string(after) {
			t.Fatal("invalid choice changed run", i)
		}
	}
	r.Echoes = 6
	if err := Command(p, good, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if r.Phase != "fighting" || !r.Landmark.Used || r.Echoes != 0 || len(r.Relics) != 1 || r.Settled {
		t.Fatal("purchase failed", r)
	}
	if err := Command(p, good, now.Add(time.Hour)); err == nil {
		t.Fatal("duplicate choice accepted")
	}
	in := action.Input{RunID: r.ID, Seq: 2, Steps: 5}
	if err := Command(p, Cmd{Type: "expedition_input", ActionInput: &in}, now.Add(time.Hour)); err == nil {
		t.Fatal("choice time accumulated combat credit")
	}
}
