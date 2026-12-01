package game

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"
	"xianxia-idle/internal/realm"
)

func journeyCommand() realm.Cmd {
	var cmd realm.Cmd
	json.Unmarshal([]byte(`{"type":"journey_claim","journey_id":"gather_1"}`), &cmd)
	return cmd
}

func snapshotJourney(t *testing.T, view WorldView, id string) realm.JourneyStatus {
	t.Helper()
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Journeys map[string]realm.JourneyStatus `json:"journeys"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	status, ok := response.Journeys[id]
	if !ok {
		t.Fatalf("world snapshot omitted authoritative status for %s", id)
	}
	return status
}

func TestWorldJourneyOfflineProgressAndClaimSurviveRestart(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("历程道友")
	if err != nil {
		t.Fatal(err)
	}
	initial, err := store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshotJourney(t, initial, "gather_1"); got != (realm.JourneyStatus{}) {
		t.Fatal("new character has invented journey progress", got)
	}
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 20}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	view, err := store.World(token)
	if err != nil || view.Offline.Seconds != 120 {
		t.Fatal("offline gathering did not settle", err, view.Offline)
	}
	if got := snapshotJourney(t, view, "gather_1"); got != (realm.JourneyStatus{Progress: 20, Ready: true}) {
		t.Fatal("offline rounds not included in authoritative status", got)
	}
	claimed, err := store.WorldCommand(token, journeyCommand())
	if err != nil || claimed.Player.Stones != 30 || claimed.Player.Cultivation != 5 {
		t.Fatal("incorrect claim transaction", err, claimed.Player)
	}
	reopened, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := reopened.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshotJourney(t, persisted, "gather_1"); got != (realm.JourneyStatus{Progress: 20, Claimed: true}) {
		t.Fatal("claim marker lost on restart", got)
	}
	if _, err := reopened.WorldCommand(token, journeyCommand()); err == nil {
		t.Fatal("restarted store paid duplicate reward")
	}
	after, err := reopened.World(token)
	if err != nil || after.Player.Stones != 30 || after.Player.Cultivation != 5 || after.LastOffline == nil || after.LastOffline.Seconds != 120 {
		t.Fatal("replay changed reward or offline history", err, after)
	}
}

func TestWorldJourneyConcurrentClaimsPayOnlyOnce(t *testing.T) {
	now := time.Unix(1000, 0)
	store, err := Open(filepath.Join(t.TempDir(), "world.json"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("并发道友")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 20}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	errors := make(chan error, 12)
	var pending sync.WaitGroup
	for i := 0; i < 12; i++ {
		pending.Add(1)
		go func() {
			defer pending.Done()
			_, err := store.WorldCommand(token, journeyCommand())
			errors <- err
		}()
	}
	pending.Wait()
	close(errors)
	succeeded := 0
	for err := range errors {
		if err == nil {
			succeeded++
		}
	}
	view, err := store.World(token)
	if err != nil || succeeded != 1 || view.Player.Stones != 30 || view.Player.Cultivation != 5 {
		t.Fatal("concurrent transactions paid more than once", succeeded, err, view.Player)
	}
}
