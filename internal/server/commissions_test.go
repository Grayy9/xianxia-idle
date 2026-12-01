package server

import (
	"encoding/json"
	"testing"
	"time"
	"xianxia-idle/internal/content"
	"xianxia-idle/internal/game"
)

func TestCommissionAPIIsAuthoritativeAndSessionIsolated(t *testing.T) {
	h, now, _ := testServer(t)
	r := request(t, h, "GET", "/api/catalog", "", nil)
	var catalog content.Catalog
	if err := json.Unmarshal(r.Body.Bytes(), &catalog); err != nil || len(catalog.Commissions) != 56 {
		t.Fatal("commission catalog", err, r.Code)
	}
	if r := request(t, h, "POST", "/api/world/command", `{"type":"commission_claim","commission_id":"commission-1"}`, nil); r.Code != 401 {
		t.Fatal("unauthenticated commission", r.Code)
	}
	cookie := create(t, h, "委托接口")
	other := create(t, h, "独立委托")
	for _, body := range []string{`{"type":"commission_accept","commission_id":"commission-1","offer_id":"delivery_herb_1"}`, `{"type":"start","action_id":"herb_1","count":20}`} {
		if r := request(t, h, "POST", "/api/world/command", body, cookie); r.Code != 200 {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	*now = now.Add(120 * time.Second)
	r = request(t, h, "POST", "/api/world/command", `{"type":"commission_claim","commission_id":"commission-1"}`, cookie)
	var view game.WorldView
	json.Unmarshal(r.Body.Bytes(), &view)
	if r.Code != 200 || view.Player.Cultivation != 2 {
		t.Fatal("delivery endpoint", r.Code, r.Body.String())
	}
	r = request(t, h, "GET", "/api/world", "", other)
	json.Unmarshal(r.Body.Bytes(), &view)
	if r.Code != 200 || view.Player.Cultivation != 0 || view.Player.CommissionBoard.Reputation != 0 || view.Player.CommissionBoard.Slots[0].OfferID != "" {
		t.Fatal("commission crossed sessions", r.Body.String())
	}
}
