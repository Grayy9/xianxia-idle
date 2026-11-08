package game

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newTestStore(t *testing.T) (*Store, *time.Time, string) {
	t.Helper()
	now := time.Date(2026, 10, 29, 8, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return store, &now, path
}

func player(t *testing.T, s *Store, token string) PlayerView {
	t.Helper()
	snap, err := s.Snapshot(token)
	if err != nil {
		t.Fatal(err)
	}
	return snap.Player
}

func TestOfflineActionsAndRestart(t *testing.T) {
	s, now, path := newTestStore(t)
	token, err := s.CreatePlayer("青玄")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetActivity(token, "herb"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(12 * time.Second)
	p := player(t, s, token)
	if (p.Herbs < 6 || p.Herbs > 12) || p.HerbXP != 2 || p.SecondsToNext != 3 {
		t.Fatalf("first settlement: %+v", p)
	}
	firstHerbs := p.Herbs
	*now = now.Add(3 * time.Second)
	if p = player(t, s, token); p.Herbs < firstHerbs+3 || p.Herbs > firstHerbs+6 {
		t.Fatalf("fractional time lost: %+v", p)
	}
	harvested := p.Herbs
	if err := s.SetActivity(token, "meditate"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(10 * time.Second)
	if p = player(t, s, token); p.Herbs != harvested || p.XP != 4 {
		t.Fatalf("activity switch: %+v", p)
	}
	reopened, err := Open(path, func() time.Time { return *now })
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(9 * time.Hour)
	if p = player(t, reopened, token); p.XP != 4+5760*2 {
		t.Fatalf("8-hour cap: %+v", p)
	}
	if p = player(t, reopened, token); p.XP != 4+5760*2 {
		t.Fatalf("duplicate settlement: %+v", p)
	}
}

func TestCraftUseAndLevel(t *testing.T) {
	s, now, _ := newTestStore(t)
	token, err := s.CreatePlayer("云岚")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CraftPill(token); err == nil {
		t.Fatal("craft without herbs succeeded")
	}
	if err := s.SetActivity(token, "herb"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(15 * time.Second)
	harvested := player(t, s, token).Herbs
	if err := s.CraftPill(token); err != nil {
		t.Fatal(err)
	}
	p := player(t, s, token)
	if p.Herbs != harvested-3 || p.Pills != 1 || p.Stones != 18 {
		t.Fatalf("craft: %+v", p)
	}
	if err := s.UsePill(token); err != nil {
		t.Fatal(err)
	}
	if p = player(t, s, token); p.Pills != 0 || p.XP != 20 || p.Level != 1 {
		t.Fatalf("use: %+v", p)
	}
	if err := s.UsePill(token); err == nil {
		t.Fatal("used missing pill")
	}
	if err := s.SetActivity(token, "combat"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(5 * time.Minute)
	p = player(t, s, token)
	if p.Level != 2 || p.XP != 140 || p.Cores != 12 || p.Stones != 138 {
		t.Fatalf("combat: %+v", p)
	}
}

func TestMarketEscrowPartialBuyAndCancel(t *testing.T) {
	s, now, _ := newTestStore(t)
	seller, _ := s.CreatePlayer("青玄")
	buyer, _ := s.CreatePlayer("云岚")
	if err := s.SetActivity(seller, "herb"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(20 * time.Second)
	harvested := player(t, s, seller).Herbs
	listing, err := s.ListItem(seller, "herb", 4, 3)
	if err != nil {
		t.Fatal(err)
	}
	if p := player(t, s, seller); p.Herbs != harvested-4 {
		t.Fatalf("not escrowed: %+v", p)
	}
	if err := s.Buy(seller, listing.ID, 1); err == nil {
		t.Fatal("self purchase succeeded")
	}
	if err := s.Buy(buyer, listing.ID, 2); err != nil {
		t.Fatal(err)
	}
	if p := player(t, s, buyer); p.Herbs != 2 || p.Stones != 14 {
		t.Fatalf("buyer: %+v", p)
	}
	if p := player(t, s, seller); p.Stones != 26 {
		t.Fatalf("seller: %+v", p)
	}
	if err := s.Buy(buyer, listing.ID, 3); err == nil {
		t.Fatal("oversold listing")
	}
	if err := s.Cancel(seller, listing.ID); err != nil {
		t.Fatal(err)
	}
	if p := player(t, s, seller); p.Herbs != harvested-2 {
		t.Fatalf("refund: %+v", p)
	}
	if err := s.Buy(buyer, listing.ID, 1); err == nil {
		t.Fatal("bought cancelled listing")
	}
	if _, err := s.ListItem(seller, "herb", -1, 3); err == nil {
		t.Fatal("negative quantity accepted")
	}
}

func TestConcurrentBuyCannotOversell(t *testing.T) {
	s, now, _ := newTestStore(t)
	seller, _ := s.CreatePlayer("青玄")
	first, _ := s.CreatePlayer("云岚")
	second, _ := s.CreatePlayer("白泽")
	if err := s.SetActivity(seller, "herb"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(5 * time.Second)
	listing, err := s.ListItem(seller, "herb", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	results := make(chan error, 2)
	for _, buyer := range []string{first, second} {
		wait.Add(1)
		go func(token string) { defer wait.Done(); results <- s.Buy(token, listing.ID, 1) }(buyer)
	}
	wait.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successful buyers = %d", successes)
	}
	if got := player(t, s, first).Herbs + player(t, s, second).Herbs; got != 1 {
		t.Fatalf("buyers received %d herbs", got)
	}
	if got := player(t, s, seller).Stones; got != 23 {
		t.Fatalf("seller stones = %d", got)
	}
}
