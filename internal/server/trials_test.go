package server

import (
	"encoding/json"
	"testing"
	"time"
	"xianxia-idle/internal/content"
	"xianxia-idle/internal/game"
)

func TestTrialAPIValidatesSessionAndKeepsCharactersIsolated(t *testing.T) {
	h, now, _ := testServer(t)
	r := request(t, h, "GET", "/api/catalog", "", nil)
	var c content.Catalog
	json.Unmarshal(r.Body.Bytes(), &c)
	if len(c.Trials) != 7 {
		t.Fatal("trial catalog missing")
	}
	if r := request(t, h, "POST", "/api/world/command", `{"type":"trial_start","trial_id":"trial_1"}`, nil); r.Code != 401 {
		t.Fatal("anonymous trial", r.Code)
	}
	cookie := create(t, h, "问道接口")
	other := create(t, h, "独立问道")
	r = request(t, h, "POST", "/api/world/command", `{"type":"trial_start","trial_id":"trial_80"}`, cookie)
	var view game.WorldView
	json.Unmarshal(r.Body.Bytes(), &view)
	if r.Code != 200 || view.Player.Current == nil || view.Player.Current.Trial == nil {
		t.Fatal("trial not authoritative", r.Code, r.Body.String())
	}
	*now = now.Add(30 * time.Second)
	r = request(t, h, "GET", "/api/world", "", cookie)
	json.Unmarshal(r.Body.Bytes(), &view)
	if view.Player.Current == nil || view.Player.Current.Phase != "reviving" {
		t.Fatal("expected failed trial")
	}
	r = request(t, h, "POST", "/api/world/command", `{"type":"trial_claim","trial_id":"trial_80"}`, cookie)
	if r.Code != 400 {
		t.Fatal("failed trial rewarded", r.Code)
	}
	r = request(t, h, "GET", "/api/world", "", other)
	view = game.WorldView{}
	json.Unmarshal(r.Body.Bytes(), &view)
	if r.Code != 200 || view.Player.Current != nil || len(view.Player.Trials) != 0 {
		t.Fatal("trial state crossed sessions", r.Body.String())
	}
}

func TestTrialVowAPIRejectsUnknownModeAndSeparatesScores(t *testing.T) {
	h, now, _ := testServer(t)
	r := request(t, h, "GET", "/api/catalog", "", nil)
	var c content.Catalog
	json.Unmarshal(r.Body.Bytes(), &c)
	if len(c.TrialVows) != 4 || !c.TrialVows[3].NoPotion || !c.TrialVows[3].NoTalisman {
		t.Fatal("vow rules missing from catalog", r.Body.String())
	}
	cookie := create(t, h, "戒律接口")
	other := create(t, h, "独立戒律")
	if r := request(t, h, "POST", "/api/world/command", `{"type":"trial_start","trial_id":"trial_1","trial_vow":"unknown"}`, cookie); r.Code != 400 {
		t.Fatal("unknown mode accepted", r.Code)
	}
	r = request(t, h, "POST", "/api/world/command", `{"type":"trial_start","trial_id":"trial_80","trial_vow":"no_potion_talisman"}`, cookie)
	var v game.WorldView
	json.Unmarshal(r.Body.Bytes(), &v)
	if r.Code != 200 || v.Player.Current.Trial.Vow != "no_potion_talisman" || len(v.Trials) != 28 {
		t.Fatal("selected vow not authoritative", r.Code, r.Body.String())
	}
	*now = now.Add(30 * time.Second)
	r = request(t, h, "GET", "/api/world", "", cookie)
	json.Unmarshal(r.Body.Bytes(), &v)
	if v.Trials["trial_80:no_potion_talisman"].LastOutcome != "defeat" || v.Trials["trial_80"].LastOutcome != "" {
		t.Fatal("vow result leaked into normal mode", v.Trials)
	}
	r = request(t, h, "GET", "/api/world", "", other)
	v = game.WorldView{}
	json.Unmarshal(r.Body.Bytes(), &v)
	if len(v.Player.Trials) != 0 || v.Trials["trial_80:no_potion_talisman"].LastOutcome != "" {
		t.Fatal("vow result crossed sessions", v.Trials)
	}
}
