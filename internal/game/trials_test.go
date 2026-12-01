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

func worldTrial(t *testing.T, v WorldView, id string) realm.TrialStatus {
	t.Helper()
	raw, _ := json.Marshal(v)
	var response struct {
		Trials map[string]realm.TrialStatus `json:"trials"`
	}
	json.Unmarshal(raw, &response)
	status, ok := response.Trials[id]
	if !ok {
		t.Fatal("world must expose authoritative trial statuses")
	}
	return status
}

func TestWorldTrialOfflineClearRestartAndConcurrentReward(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("试炼存档")
	if err != nil {
		t.Fatal(err)
	}
	v, err := store.World(token)
	if err != nil || !worldTrial(t, v, "trial_1").CanStart {
		t.Fatal("new character cannot start", err)
	}
	// Strong fixture only; real engine resolves every wave and persists it.
	w := store.state.Players[token].World
	for _, id := range []string{"physique", "mind", "attack", "guard"} {
		w.Dimensions[id] = realm.Progress("99999999")
	}
	realm.Refresh(w)
	w.HP = w.MaxHP
	w.MP = w.MaxMP
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "trial_start", TrialID: "trial_1"}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(6 * time.Second)
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	store, err = Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	v, err = store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(v.Offline)
	var offline struct {
		Clears int `json:"trial_clears"`
	}
	json.Unmarshal(raw, &offline)
	if got := worldTrial(t, v, "trial_1"); got.Clears != 1 || !got.Ready || offline.Clears != 1 || v.Offline.Wins != 0 {
		t.Fatal("offline trial not separated from ordinary wins", got, offline, v.Offline)
	}
	results := make(chan error, 12)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.WorldCommand(token, realm.Cmd{Type: "trial_claim", TrialID: "trial_1"})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	v, err = store.World(token)
	if err != nil || success != 1 || v.Player.Stones != 30 || v.Player.Cultivation != 5 || !worldTrial(t, v, "trial_1").Claimed {
		t.Fatal("duplicate trial reward", success, err, v)
	}
	store, err = Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "trial_claim", TrialID: "trial_1"}); err == nil {
		t.Fatal("reward replay after restart")
	}
}

func TestWorldTrialFailedSavePreservesUnclaimedReward(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("试炼回滚")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	p := store.state.Players[token].World
	p.Trials = map[string]realm.TrialRecord{"trial_1": {Clears: 1, BestTicks: 3}}
	before := realm.Clone(p)
	store.path = t.TempDir()
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "trial_claim", TrialID: "trial_1"}); err == nil {
		t.Fatal("expected failed save")
	}
	if !reflect.DeepEqual(before, realm.Clone(store.state.Players[token].World)) {
		t.Fatal("failed save changed reward state")
	}
	store.path = file
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "trial_claim", TrialID: "trial_1"}); err != nil {
		t.Fatal(err)
	}
}
