package game

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
	"xianxia-idle/internal/action"
	"xianxia-idle/internal/realm"
)

func TestExpeditionStoreRestartAndConcurrentInput(t *testing.T) {
	now := time.Unix(1000, 0)
	path := filepath.Join(t.TempDir(), "world.json")
	s, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.CreatePlayer("动作存档")
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.WorldCommand(token, realm.Cmd{Type: "expedition_start", Level: 1})
	if err != nil {
		t.Fatal(err)
	}
	in := action.Input{RunID: v.Player.Expedition.Run.ID, Seq: 1, Steps: 2, Move: 1}
	now = now.Add(100 * time.Millisecond)
	results := make(chan error, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := s.WorldCommand(token, realm.Cmd{Type: "expedition_input", ActionInput: &in})
			results <- e
		}()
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
		t.Fatal("replayed input", success)
	}
	s, err = Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(8 * time.Hour)
	v, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if r := v.Player.Expedition.Run; r.Tick != 2 || r.Seq != 1 || r.Player.X != 146 || v.Player.HP != 92 {
		t.Fatal("restart advanced run", r)
	}
	if _, err = s.WorldCommand(token, realm.Cmd{Type: "list", ItemID: "herb_1", Quantity: 1, Price: 1}); err == nil {
		t.Fatal("market bypassed action lock")
	}
}

func TestExpeditionStoreSaveFailureRollsBackSettlement(t *testing.T) {
	now := time.Unix(1000, 0)
	path := filepath.Join(t.TempDir(), "world.json")
	s, _ := Open(path, func() time.Time { return now })
	token, _ := s.CreatePlayer("动作回滚")
	v, err := s.WorldCommand(token, realm.Cmd{Type: "expedition_start", Level: 1})
	if err != nil {
		t.Fatal(err)
	}
	w := s.state.Players[token].World
	r := w.Expedition.Run
	r.Room = 5
	r.Player.X = 1850
	for i := range r.Enemies {
		r.Enemies[i].HP = 0
	}
	now = now.Add(50 * time.Millisecond)
	in := action.Input{RunID: v.Player.Expedition.Run.ID, Seq: 1, Steps: 1}
	s.path = t.TempDir() // Atomic file replace cannot replace a directory.
	if _, err = s.WorldCommand(token, realm.Cmd{Type: "expedition_input", ActionInput: &in}); err == nil {
		t.Fatal("save unexpectedly succeeded")
	}
	if w = s.state.Players[token].World; w.Stones != 20 || w.Expedition.Run.Settled || w.Expedition.Run.Tick != 0 {
		t.Fatal("failed save committed", w)
	}
	s.path = path
	v, err = s.WorldCommand(token, realm.Cmd{Type: "expedition_input", ActionInput: &in})
	if err != nil {
		t.Fatal(err)
	}
	if v.Player.Stones != 30 || v.Player.ExpeditionClears != 1 {
		t.Fatal("retry settlement failed", v.Player)
	}
	if _, err = s.WorldCommand(token, realm.Cmd{Type: "expedition_input", ActionInput: &in}); err == nil {
		t.Fatal("reward replay succeeded")
	}
	v, err = s.World(token)
	if err != nil || v.Player.Stones != 30 {
		t.Fatal("reward paid twice")
	}
}
