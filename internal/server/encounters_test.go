package server

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
	"xianxia-idle/internal/action"
	"xianxia-idle/internal/game"
	"xianxia-idle/internal/realm"
)

func TestEncounterAPIHonorsSessionAndRejectsClientPrices(t *testing.T) {
	h, now, file := testServer(t)
	if r := request(t, h, "POST", "/api/world/command", `{"type":"expedition_encounter","option_id":"spirit"}`, nil); r.Code != 401 {
		t.Fatal("anonymous choice", r.Code)
	}
	cookie := create(t, h, "奇遇接口")
	other := create(t, h, "独立奇遇")
	r := request(t, h, "POST", "/api/world/command", `{"type":"expedition_start","level":1}`, cookie)
	if r.Code != 200 {
		t.Fatal(r.Body.String())
	}
	// Seed only the temp test save at the public transaction boundary.
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]json.RawMessage
	json.Unmarshal(raw, &document)
	var players map[string]map[string]json.RawMessage
	json.Unmarshal(document["players"], &players)
	var p realm.State
	json.Unmarshal(players[cookie.Value]["world"], &p)
	run := p.Expedition.Run
	run.Phase = "encounter"
	run.Echoes = 6
	run.Landmark = &action.Landmark{ID: run.ID + ":1", Kind: "shop", X: 1050, Offers: []action.Offer{{ID: "spirit", Title: "聚灵珠", Cost: 6}}}
	players[cookie.Value]["world"], _ = json.Marshal(p)
	document["players"], _ = json.Marshal(players)
	raw, _ = json.Marshal(document)
	if err = os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := game.Open(file, func() time.Time { return *now })
	if err != nil {
		t.Fatal(err)
	}
	h = New(store, "../../web")
	body := fmt.Sprintf(`{"type":"expedition_encounter","run_id":%q,"room":1,"encounter_id":%q,"option_id":"spirit"}`, run.ID, run.Landmark.ID)
	r = request(t, h, "POST", "/api/world/command", body, cookie)
	var v game.WorldView
	json.Unmarshal(r.Body.Bytes(), &v)
	if r.Code != 200 || v.Player.Expedition.Run.Echoes != 0 || len(v.Player.Expedition.Run.Relics) != 1 {
		t.Fatal("purchase", r.Code, r.Body.String())
	}
	if r = request(t, h, "POST", "/api/world/command", body, cookie); r.Code != 400 {
		t.Fatal("duplicate choice")
	}
	if r = request(t, h, "POST", "/api/world/command", `{"type":"expedition_encounter","cost":0}`, cookie); r.Code != 400 {
		t.Fatal("client price accepted")
	}
	r = request(t, h, "GET", "/api/world", "", other)
	v = game.WorldView{}
	json.Unmarshal(r.Body.Bytes(), &v)
	if v.Player.Expedition != nil || v.Player.Stones != 20 {
		t.Fatal("encounter crossed sessions")
	}
}
