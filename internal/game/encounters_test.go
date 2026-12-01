package game

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
	"xianxia-idle/internal/action"
	"xianxia-idle/internal/realm"
)

func shopStore(t *testing.T) (*Store, string, *time.Time, string) {
	t.Helper()
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "state.json")
	s, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.CreatePlayer("奇遇存档")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.WorldCommand(token, realm.Cmd{Type: "expedition_start", Level: 1}); err != nil {
		t.Fatal(err)
	}
	r := s.state.Players[token].World.Expedition.Run
	r.Phase = "encounter"
	r.Echoes = 6
	r.Landmark = &action.Landmark{ID: r.ID + ":1", Kind: "shop", X: 1050, Offers: []action.Offer{{ID: "spirit", Title: "聚灵珠", Cost: 6}}}
	if _, err = s.World(token); err != nil {
		t.Fatal(err)
	}
	return s, token, &now, file
}
func TestEncounterRestartAndConcurrentPurchaseAreOnce(t *testing.T) {
	s, token, now, file := shopStore(t)
	*now = now.Add(8 * time.Hour)
	s, err := Open(file, func() time.Time { return *now })
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	r := v.Player.Expedition.Run
	if r.Settled || r.Phase != "encounter" || r.Tick != 0 || r.Echoes != 6 {
		t.Fatal("restart changed pending encounter", r)
	}
	c := realm.Cmd{Type: "expedition_encounter", RunID: r.ID, Room: 1, EncounterID: r.Landmark.ID, OptionID: "spirit"}
	results := make(chan error, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := s.WorldCommand(token, c); results <- e }()
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("duplicate purchase", success)
	}
	s, err = Open(file, func() time.Time { return *now })
	if err != nil {
		t.Fatal(err)
	}
	v, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	r = v.Player.Expedition.Run
	if r.Echoes != 0 || len(r.Relics) != 1 || !r.Landmark.Used || v.Player.Stones != 20 || v.Player.Cultivation != 0 {
		t.Fatal("purchase not persisted or leaked permanent resources")
	}
	if _, err = s.WorldCommand(token, c); err == nil {
		t.Fatal("restart bought twice")
	}
}
func TestEncounterSaveFailureRollsBackPaymentAndRelic(t *testing.T) {
	s, token, _, file := shopStore(t)
	r := s.state.Players[token].World.Expedition.Run
	c := realm.Cmd{Type: "expedition_encounter", RunID: r.ID, Room: 1, EncounterID: r.Landmark.ID, OptionID: "spirit"}
	s.path = t.TempDir()
	if _, err := s.WorldCommand(token, c); err == nil {
		t.Fatal("save unexpectedly succeeded")
	}
	r = s.state.Players[token].World.Expedition.Run
	if r.Echoes != 6 || len(r.Relics) != 0 || r.Landmark.Used || r.Phase != "encounter" {
		t.Fatal("failed save committed encounter")
	}
	s.path = file
	if _, err := s.WorldCommand(token, c); err != nil {
		t.Fatal("could not safely retry", err)
	}
}
