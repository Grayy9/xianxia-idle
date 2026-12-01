package game

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
	"xianxia-idle/internal/realm"
)

func worldCommissions(t *testing.T, v WorldView) realm.CommissionView {
	t.Helper()
	raw, _ := json.Marshal(v)
	var snapshot struct {
		Board realm.CommissionView `json:"commissions"`
	}
	json.Unmarshal(raw, &snapshot)
	if len(snapshot.Board.Slots) != 3 {
		t.Fatal("world must expose three authoritative slots")
	}
	return snapshot.Board
}

func TestWorldCommissionFailedSaveDoesNotConsumeOrReward(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("委托回滚")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "commission_accept", CommissionID: "commission-1", OfferID: "delivery_herb_1"}); err != nil {
		t.Fatal(err)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 20}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(120 * time.Second)
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	before := realm.Clone(store.state.Players[token].World)
	store.path = t.TempDir() // A directory cannot be replaced by a JSON state file.
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "commission_claim", CommissionID: "commission-1"}); err == nil {
		t.Fatal("expected save failure")
	}
	if !reflect.DeepEqual(before, realm.Clone(store.state.Players[token].World)) {
		t.Fatal("failed save consumed inventory or committed reward")
	}
	store.path = file
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "commission_claim", CommissionID: "commission-1"}); err != nil {
		t.Fatal("retry after storage recovery failed", err)
	}
}

func TestWorldCommissionOfflineConcurrentClaimAndRechargePersist(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("委托存档")
	if err != nil {
		t.Fatal(err)
	}
	initial, err := store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	id := worldCommissions(t, initial).Slots[0].ID
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "commission_accept", CommissionID: id, OfferID: "delivery_herb_1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 20}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	view, err := store.World(token)
	if err != nil || !worldCommissions(t, view).Slots[0].Ready {
		t.Fatal("offline delivery not ready", err)
	}
	before := view.Player.Inventory["herb"]
	results := make(chan error, 12)
	var pending sync.WaitGroup
	for i := 0; i < 12; i++ {
		pending.Add(1)
		go func() {
			defer pending.Done()
			_, err := store.WorldCommand(token, realm.Cmd{Type: "commission_claim", CommissionID: id})
			results <- err
		}()
	}
	pending.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("concurrent reward count", success)
	}
	store, err = Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	view, err = store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	board := worldCommissions(t, view)
	if view.Player.Inventory["herb"] != before-24 || view.Player.Cultivation != 2 || board.Reputation != 1 || board.Slots[0].ID != "" || !board.NextAt.Equal(now.Add(8*time.Hour)) {
		t.Fatal("committed state lost", view, board)
	}
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "commission_claim", CommissionID: id}); err == nil {
		t.Fatal("old claim after restart accepted")
	}
	now = now.Add(8 * time.Hour)
	view, err = store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if next := worldCommissions(t, view).Slots[0].ID; next == "" || next == id {
		t.Fatal("recharge did not persist new identity", next)
	}
}
