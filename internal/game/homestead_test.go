package game

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
	"xianxia-idle/internal/realm"
)

func TestWorldHomesteadConcurrentUpgradeRollbackAndOfflineRestore(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("洞府事务")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	p := store.state.Players[token].World
	p.Stones = 100
	p.Inventory["herb"], p.Inventory["wood_1"], p.Inventory["ore_1"] = 100, 100, 100
	rank := 0
	cmd := realm.Cmd{Type: "homestead_upgrade", FacilityID: "herb", ExpectedRank: &rank}
	before := realm.Clone(p)
	store.path = t.TempDir()
	if _, err = store.WorldCommand(token, cmd); err == nil || !reflect.DeepEqual(before, realm.Clone(store.state.Players[token].World)) {
		t.Fatal("failed save changed home resources", err)
	}
	store.path = file
	results := make(chan error, 12)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := store.WorldCommand(token, cmd); results <- err }()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	v, err := store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if success != 1 || v.Player.Stones != 80 || v.Player.Inventory["herb"] != 76 || v.Homestead.Facilities["herb"].Rank != 1 {
		t.Fatal("concurrent old ranks spent twice", success, v.Homestead, v.Player.Stones)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "homestead_focus", FacilityID: "herb"}); err != nil {
		t.Fatal(err)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 20}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(7 * time.Second)
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	store, err = Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	v, err = store.World(token)
	if err != nil || v.Player.Skills["herb"].XP != "105" || v.Player.Completed["herb_1"] != 20 || v.Homestead.Active != "herb" || v.Homestead.Facilities["herb"].XPPercent != 5 {
		t.Fatal("home study did not survive battle-independent restart", err, v.Homestead, v.Player.Skills["herb"])
	}
}
