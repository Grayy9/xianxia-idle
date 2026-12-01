package game

import (
	"encoding/json"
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

func TestWorldRejectsStaleQueueOperationsWithoutLosingAdvance(t *testing.T) {
	for _, operation := range []string{"queue_remove", "queue_move", "queue_update"} {
		t.Run(operation, func(t *testing.T) {
			now := time.Unix(1000, 0)
			file := filepath.Join(t.TempDir(), "world.json")
			store, err := Open(file, func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			token, err := store.CreatePlayer("队列道友")
			if err != nil {
				t.Fatal(err)
			}
			var displayed WorldView
			for _, cmd := range []realm.Cmd{{Type: "start", ActionID: "herb_1", Count: 1}, {Type: "enqueue", ActionID: "wood_1", Count: 1}, {Type: "enqueue", ActionID: "ore_1", Count: 2}, {Type: "enqueue", ActionID: "beast_1", Count: 3}} {
				displayed, err = store.WorldCommand(token, cmd)
				if err != nil {
					t.Fatal(err)
				}
			}
			now = now.Add(6 * time.Second)
			cmd := realm.Cmd{Type: operation, Index: 0, To: 1, Count: 9, ExpectedQueue: displayed.Player.Queue}
			if _, err := store.WorldCommand(token, cmd); err == nil {
				t.Fatal("stale operation modified the next queued job")
			}
			actual, err := store.World(token)
			if err != nil {
				t.Fatal(err)
			}
			if actual.Player.Current == nil || actual.Player.Current.ActionID != "wood_1" || len(actual.Player.Queue) != 2 || actual.Player.Queue[0].ActionID != "ore_1" || actual.Player.Queue[0].Count != 2 || actual.Player.Queue[1].ActionID != "beast_1" {
				t.Fatal("rejecting stale operation lost or changed tasks", actual.Player)
			}
			herbs := actual.Player.Inventory["herb"]
			if herbs < 3 || herbs > 6 || actual.Player.Stones != 20 {
				t.Fatal("natural completion was lost or charged", actual.Player)
			}
			reopened, err := Open(file, func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			restored, err := reopened.World(token)
			if err != nil {
				t.Fatal(err)
			}
			if restored.Player.Inventory["herb"] != herbs || len(restored.Player.Queue) != 2 {
				t.Fatal("restart replayed rewards or lost the protected queue")
			}
			cmd.ExpectedQueue = restored.Player.Queue
			valid, err := reopened.WorldCommand(token, cmd)
			if err != nil {
				t.Fatal("fresh snapshot should permit the requested operation", err)
			}
			if valid.Player.Current.ActionID != "wood_1" || valid.Player.Inventory["herb"] != herbs {
				t.Fatal("fresh queue operation changed current work or replayed rewards")
			}
		})
	}
}

func TestFullPresetReplacementSurvivesRestart(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("配装道友")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"} {
		if _, err := store.WorldCommand(token, realm.Cmd{Type: "preset_save", Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	for _, cmd := range []realm.Cmd{{Type: "branch", Branch: "bow"}, {Type: "preset_save", Name: "甲"}} {
		if _, err := store.WorldCommand(token, cmd); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.WorldCommand(token, realm.Cmd{Type: "preset_save", Name: "额外"}); err == nil {
		t.Fatal("new preset exceeded limit")
	}
	reopened, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	view, err := reopened.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Player.Presets) != 10 || view.Player.Presets["甲"].Branch != "bow" || view.Player.Presets["乙"].Branch != "sword" || view.Player.Stones != 20 {
		t.Fatal("replacement lost at restart or changed other presets", view.Player.Presets)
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

func TestOfflineSummaryIncludesNewEquipmentAndNetCosts(t *testing.T) {
	now := time.Unix(1000, 0)
	p := realm.New("仙人", "seed", now)
	p.Inventory["ore_1"] = 6
	p.Equipment = append(p.Equipment, realm.Equipment{ID: "old", ItemID: "weapon_sword_1"})
	if err := realm.Command(p, realm.Cmd{Type: "start", ActionID: "craft_weapon_sword_1", Count: 2}, now); err != nil {
		t.Fatal(err)
	}
	summary := advanceWorld(p, now.Add(31*time.Second))
	raw, _ := json.Marshal(summary)
	var got struct {
		Equipment []realm.Equipment `json:"equipment"`
		Stones    int64             `json:"stones"`
		Phase     string            `json:"phase"`
	}
	json.Unmarshal(raw, &got)
	if len(got.Equipment) != 2 || got.Equipment[0].ID == "old" || got.Stones != -2 || got.Phase != "idle" {
		t.Fatal("incomplete offline summary", string(raw))
	}
	again := advanceWorld(p, now.Add(32*time.Second))
	raw, _ = json.Marshal(again)
	json.Unmarshal(raw, &got)
	if len(got.Equipment) != 0 || got.Stones != 0 {
		t.Fatal("offline rewards replayed", string(raw))
	}
}
func TestOfflineSummaryIncludesMeditationDimensionAndCultivation(t *testing.T) {
	now := time.Unix(1000, 0)
	p := realm.New("仙人", "seed", now)
	p.BossWins["zone_1"] = true
	realm.Command(p, realm.Cmd{Type: "start", ActionID: "meditate_1", Count: 2}, now)
	summary := advanceWorld(p, now.Add(31*time.Second))
	raw, _ := json.Marshal(summary)
	var got struct {
		Cultivation int64 `json:"cultivation"`
	}
	json.Unmarshal(raw, &got)
	if got.Cultivation != 4 || summary.XP["dimension:physique"] != "12" {
		t.Fatal("meditation gains missing", string(raw))
	}
}

func TestLastOfflineReportSurvivesRefreshAndReopen(t *testing.T) {
	now := time.Unix(1000, 0)
	path := filepath.Join(t.TempDir(), "report.json")
	s, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, _ := s.CreatePlayer("仙人")
	s.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "herb_1", Count: 1})
	now = now.Add(31 * time.Second)
	w, err := s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(w)
	var got struct {
		Last *OfflineSummary `json:"last_offline_summary"`
	}
	json.Unmarshal(raw, &got)
	if got.Last == nil || got.Last.Seconds != 31 || got.Last.Items["herb"] < 3 {
		t.Fatal("last report not saved", string(raw))
	}
	amount := got.Last.Items["herb"]
	now = now.Add(time.Second)
	w, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(w)
	json.Unmarshal(raw, &got)
	if w.Offline.Seconds != 0 || got.Last == nil || got.Last.Items["herb"] != amount {
		t.Fatal("refresh overwrote report")
	}
	s, err = Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	w, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(w)
	json.Unmarshal(raw, &got)
	if got.Last == nil || got.Last.Seconds != 31 || got.Last.Items["herb"] != amount {
		t.Fatal("report lost after restart")
	}
}

func TestOfflineSummaryReportsNewDefeatsWithoutReplayingThem(t *testing.T) {
	now := time.Unix(1000, 0)
	p := realm.New("仙人", "seed", now)
	if err := realm.Command(p, realm.Cmd{Type: "start", ActionID: "combat_80_1", Count: 1}, now); err != nil {
		t.Fatal(err)
	}
	summary := advanceWorld(p, now.Add(25*time.Second))
	if summary.Deaths != 1 || p.Deaths != 1 {
		t.Fatalf("offline defeat missing: %+v", summary)
	}
	again := advanceWorld(p, now.Add(26*time.Second))
	if again.Deaths != 0 || p.Deaths != 1 {
		t.Fatalf("defeat replayed: %+v", again)
	}
}

func TestSavedOfflineReportIncludesDefeatsAfterRestart(t *testing.T) {
	now := time.Unix(1000, 0)
	path := filepath.Join(t.TempDir(), "offline-defeats.json")
	s, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.CreatePlayer("青玄")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.WorldCommand(token, realm.Cmd{Type: "start", ActionID: "combat_80_1", Count: 0}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(60 * time.Second)
	w, err := s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if w.Offline.Deaths != 1 || w.LastOffline == nil || w.LastOffline.Deaths != 1 {
		t.Fatalf("combat defeat missing from offline report: offline=%+v saved=%+v", w.Offline, w.LastOffline)
	}
	now = now.Add(time.Second)
	w, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if w.Offline.Deaths != 0 || w.LastOffline == nil || w.LastOffline.Deaths != 1 {
		t.Fatalf("refresh replayed or replaced saved defeat report: offline=%+v saved=%+v", w.Offline, w.LastOffline)
	}
	s, err = Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	w, err = s.World(token)
	if err != nil {
		t.Fatal(err)
	}
	if w.LastOffline == nil || w.LastOffline.Deaths != 1 {
		t.Fatalf("saved defeat count lost after restart: %+v", w.LastOffline)
	}
}
