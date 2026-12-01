package game

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
	"xianxia-idle/internal/realm"
)

func TestWorldTrialVowPersistsRestrictionAndRollsBackFailedStart(t *testing.T) {
	now := time.Unix(1000, 0)
	file := filepath.Join(t.TempDir(), "world.json")
	store, err := Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	token, err := store.CreatePlayer("戒律存档")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.World(token); err != nil {
		t.Fatal(err)
	}
	p := store.state.Players[token].World
	for _, id := range []string{"physique", "mind", "attack", "guard"} {
		p.Dimensions[id] = realm.Progress("99999999")
	}
	realm.Refresh(p)
	p.HP, p.MP = p.MaxHP, 0
	p.Inventory["mana_dew"], p.Inventory["talisman_1"] = 3, 3
	p.Consumables["potion"], p.Consumables["talisman"] = "mana_dew", "talisman_1"
	cmd := realm.Cmd{Type: "trial_start", TrialID: "trial_1", TrialVow: "no_potion_talisman"}
	before := realm.Clone(p)
	store.path = t.TempDir()
	if _, err = store.WorldCommand(token, cmd); err == nil || !reflect.DeepEqual(before, realm.Clone(store.state.Players[token].World)) {
		t.Fatal("failed save changed current vow", err)
	}
	store.path = file
	if _, err = store.WorldCommand(token, cmd); err != nil {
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
	v, err := store.World(token)
	if err != nil {
		t.Fatal(err)
	}
	s := worldTrial(t, v, "trial_1:no_potion_talisman")
	if s.Clears != 1 || s.Ready || worldTrial(t, v, "trial_1").Clears != 0 || v.Player.Inventory["mana_dew"] != 3 || v.Player.Inventory["talisman_1"] != 3 || v.Offline.TrialClears != 1 || v.Offline.Wins != 0 {
		t.Fatal("vow did not survive saved fight", s, v.Offline, v.Player.Inventory)
	}
	if _, err = store.WorldCommand(token, realm.Cmd{Type: "trial_claim", TrialID: "trial_1", TrialVow: "no_potion_talisman"}); err == nil {
		t.Fatal("vow paid first-clear reward")
	}
	store, err = Open(file, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	v, err = store.World(token)
	if err != nil || worldTrial(t, v, "trial_1:no_potion_talisman").Clears != 1 || v.Player.Stones != 20 {
		t.Fatal("vow score missing after restart", err)
	}
}
