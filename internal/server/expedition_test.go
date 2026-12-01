package server

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
	"xianxia-idle/internal/game"
)

func TestExpeditionAPIUsesSessionAndRejectsClientDamage(t *testing.T) {
	h, now, _ := testServer(t)
	if r := request(t, h, "POST", "/api/world/command", `{"type":"expedition_start","level":1}`, nil); r.Code != 401 {
		t.Fatal("anonymous start", r.Code)
	}
	cookie := create(t, h, "横版接口")
	other := create(t, h, "独立横版")
	r := request(t, h, "POST", "/api/world/command", `{"type":"expedition_start","level":1}`, cookie)
	var v game.WorldView
	json.Unmarshal(r.Body.Bytes(), &v)
	if r.Code != 200 || v.Player.Expedition.Run.Phase != "fighting" {
		t.Fatal("start failed", r.Body.String())
	}
	*now = now.Add(100 * time.Millisecond)
	body := fmt.Sprintf(`{"type":"expedition_input","action_input":{"run_id":%q,"seq":1,"steps":2,"move":1}}`, v.Player.Expedition.Run.ID)
	r = request(t, h, "POST", "/api/world/command", body, cookie)
	if r.Code != 200 {
		t.Fatal("input failed", r.Body.String())
	}
	if r = request(t, h, "POST", "/api/world/command", body, cookie); r.Code != 400 {
		t.Fatal("replay accepted")
	}
	if r = request(t, h, "POST", "/api/world/command", `{"type":"expedition_input","action_input":{"damage":9999}}`, cookie); r.Code != 400 {
		t.Fatal("client damage accepted")
	}
	r = request(t, h, "GET", "/api/world", "", other)
	v = game.WorldView{}
	json.Unmarshal(r.Body.Bytes(), &v)
	if v.Player.Expedition != nil || v.Player.Stones != 20 {
		t.Fatal("cross character action")
	}
}
