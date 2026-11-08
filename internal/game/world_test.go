package game

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"xianxia-idle/internal/realm"
)

func TestWorldPersistenceAndTrading(t *testing.T) {
	now := time.Unix(1000, 0)
	path := filepath.Join(t.TempDir(), "world.json")
	s, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreatePlayer("仙人甲")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreatePlayer("仙人乙")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 1}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(6 * time.Second)
	w, err := s.World(a)
	if err != nil || w.Player.Inventory["herb"] < 3 {
		t.Fatal(w, err)
	}
	_, err = s.WorldCommand(a, realm.Cmd{Type: "list", ItemID: "herb", Quantity: 2, Price: 3})
	if err != nil {
		t.Fatal(err)
	}
	w, err = s.World(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Listings) != 1 {
		t.Fatalf("expected listing, got %+v", w)
	}
	id := w.Listings[0].ID
	w, err = s.WorldCommand(b, realm.Cmd{Type: "buy", ListingID: id, Quantity: 1})
	if err != nil || w.Player.Inventory["herb"] != 1 || w.Player.Stones != 17 {
		t.Fatal(w, err)
	}
	s2, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	w, err = s2.World(a)
	if err != nil {
		t.Fatal(err)
	}
	if w.Player.Stones != 23 {
		t.Fatal(w.Player.Stones)
	}
	if s2.SetActivity(a, "herb") == nil {
		t.Fatal("legacy duplicate generation")
	}
	if _, err := s2.WorldCommand(b, realm.Cmd{Type: "buy", ListingID: id, Quantity: 999}); err == nil {
		t.Fatal("oversold")
	}
}
func TestWorldFailedCommandDoesNotLoseReserved(t *testing.T) {
	now := time.Unix(1000, 0)
	s, _ := Open(filepath.Join(t.TempDir(), "w.json"), func() time.Time { return now })
	a, _ := s.CreatePlayer("仙人甲")
	s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 1})
	now = now.Add(6 * time.Second)
	s.World(a)
	w, _ := s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "alchemy_1", Count: 1})
	stock := w.Player.Inventory["herb"]
	_, err := s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "alchemy_80"})
	if err == nil {
		t.Fatal("allowed")
	}
	w, _ = s.World(a)
	if w.Player.Inventory["herb"] != stock || w.Player.Current.ActionID != "alchemy_1" {
		t.Fatal("transaction not rolled back")
	}
}
func TestWorldConcurrentBuyConservesEscrow(t *testing.T) {
	now := time.Unix(1000, 0)
	s, _ := Open(filepath.Join(t.TempDir(), "w.json"), func() time.Time { return now })
	a, _ := s.CreatePlayer("卖方仙人")
	b, _ := s.CreatePlayer("买方仙人")
	s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 1})
	now = now.Add(6 * time.Second)
	s.WorldCommand(a, realm.Cmd{Type: "list", ItemID: "herb", Quantity: 1, Price: 5})
	w, _ := s.World(b)
	id := w.Listings[0].ID
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { _, e := s.WorldCommand(b, realm.Cmd{Type: "buy", ListingID: id, Quantity: 1}); results <- e }()
	}
	success := 0
	for i := 0; i < 2; i++ {
		if <-results == nil {
			success++
		}
	}
	w, _ = s.World(b)
	if success != 1 || w.Player.Stones != 15 || w.Player.Inventory["herb"] != 1 {
		t.Fatal(success, w.Player)
	}
}
func TestWorldOfflineReportsDeltaXP(t *testing.T) {
	now := time.Unix(1000, 0)
	s, _ := Open(filepath.Join(t.TempDir(), "w.json"), func() time.Time { return now })
	a, _ := s.CreatePlayer("仙人甲")
	s.WorldCommand(a, realm.Cmd{Type: "start", ActionID: "herb_1"})
	now = now.Add(time.Minute)
	s.World(a)
	now = now.Add(time.Minute)
	w, _ := s.World(a)
	if w.Offline.XP["herb"] == w.Player.Skills["herb"].XP {
		t.Fatal("offline shows total XP instead of earned XP")
	}
}
func TestSaveRetriesTransientWindowsFileLock(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows rename sharing behavior")
	}
	s, err := Open(filepath.Join(t.TempDir(), "state.json"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreatePlayer("先来仙人"); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	closed := make(chan struct{})
	go func() { time.Sleep(40 * time.Millisecond); f.Close(); close(closed) }()
	_, err = s.CreatePlayer("后来仙人")
	<-closed
	if err != nil {
		t.Fatal("transient read lock prevented saving", err)
	}
}
