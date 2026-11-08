package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHarvestRandomRangeAndBatchEquivalence(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	initial := playerState{Activity: "herb", LastTick: start, HarvestSeed: "fixed-test-seed"}
	oneByOne, batch := initial, initial
	seen := map[int64]bool{}
	for i := 1; i <= 100; i++ {
		before := oneByOne.Herbs
		settle(&oneByOne, start.Add(time.Duration(i)*actionPeriod))
		yield := oneByOne.Herbs - before
		if yield < 3 || yield > 6 {
			t.Fatalf("harvest yield out of range: %d", yield)
		}
		seen[yield] = true
	}
	settle(&batch, start.Add(100*actionPeriod))
	if len(seen) != 4 || batch.Herbs != oneByOne.Herbs || batch.HarvestRolls != 100 || batch.HerbXP != 100 {
		t.Fatalf("batch differs or no variation: seen=%v batch=%+v online=%+v", seen, batch, oneByOne)
	}
	before := batch
	settle(&batch, batch.LastTick)
	if batch.Herbs != before.Herbs || batch.HarvestRolls != before.HarvestRolls {
		t.Fatal("same timestamp rolled again")
	}
}

func TestHarvestLegacySeedAndRestart(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "legacy.json")
	data := `{"players":{"legacy":{"name":"旧修士","herbs":7,"activity":"herb","last_tick":"2026-11-01T00:00:00Z"}},"listings":{}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path, func() time.Time { return start.Add(10 * time.Second) })
	if err != nil {
		t.Fatal(err)
	}
	if s.state.Players["legacy"].HarvestSeed == "" {
		t.Fatal("legacy seed missing")
	}
	before := player(t, s, "legacy")
	reopened, err := Open(path, func() time.Time { return start.Add(10 * time.Second) })
	if err != nil {
		t.Fatal(err)
	}
	after := player(t, reopened, "legacy")
	if before.Herbs != after.Herbs || reopened.state.Players["legacy"].HarvestRolls != 2 {
		t.Fatal("restart duplicated or rerolled settled harvest")
	}
	if before.Herbs < 13 || before.Herbs > 19 {
		t.Fatalf("legacy stock lost: %+v", before)
	}
}

func TestHarvestFailedSaveDoesNotConsumeRolls(t *testing.T) {
	s, now, path := newTestStore(t)
	token, err := s.CreatePlayer("试药人")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetActivity(token, "herb"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(10 * time.Second)
	expected := *s.state.Players[token]
	settle(&expected, *now)
	s.path = t.TempDir() // A directory cannot be replaced by the save file.
	if _, err = s.Snapshot(token); err == nil {
		t.Fatal("expected save failure")
	}
	if s.state.Players[token].HarvestRolls != 0 || s.state.Players[token].Herbs != 0 {
		t.Fatal("failed transaction consumed randomness or granted items")
	}
	s.path = path
	got := player(t, s, token)
	if got.Herbs != expected.Herbs {
		t.Fatal("retry changed harvest outcome")
	}
}

func TestHarvestOfflineCapIncludesRandomDraws(t *testing.T) {
	p := playerState{Activity: "herb", LastTick: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), HarvestSeed: "offline"}
	end := p.LastTick.Add(9 * time.Hour)
	settle(&p, end)
	if p.HarvestRolls != maxOfflineTicks || p.HerbXP != maxOfflineTicks || p.Herbs < 3*maxOfflineTicks || p.Herbs > 6*maxOfflineTicks {
		t.Fatalf("offline cap mismatch: %+v", p)
	}
	before := p.Herbs
	settle(&p, end)
	if p.Herbs != before {
		t.Fatal("offline cap rerolled")
	}
}
