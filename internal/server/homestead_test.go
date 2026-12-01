package server

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
	"xianxia-idle/internal/content"
	"xianxia-idle/internal/game"
)

func TestHomesteadAPIUsesAuthoritativeRankAndSessionIsolation(t *testing.T) {
	h, now, _ := testServer(t)
	r := request(t, h, "GET", "/api/catalog", "", nil)
	var c content.Catalog
	json.Unmarshal(r.Body.Bytes(), &c)
	if len(c.Facilities) != 4 {
		t.Fatal("missing home catalog")
	}
	if r := request(t, h, "POST", "/api/world/command", `{"type":"homestead_upgrade","facility_id":"herb","expected_rank":0}`, nil); r.Code != 401 {
		t.Fatal("anonymous build", r.Code)
	}
	cookie := create(t, h, "洞府接口")
	other := create(t, h, "独立洞府")
	for _, body := range []string{`{"type":"homestead_upgrade","facility_id":"herb"}`, `{"type":"homestead_focus","facility_id":"unknown"}`, `{"type":"homestead_upgrade","facility_id":"herb","expected_rank":0}`} {
		r = request(t, h, "POST", "/api/world/command", body, cookie)
		if r.Code != 400 {
			t.Fatal("invalid or unfunded home command accepted", body, r.Code)
		}
	}
	// Gather through the public API so the funded upgrade also exercises the
	// real session boundary, without injecting player inventory into the server.
	for _, job := range []struct {
		id    string
		count int
	}{{"herb_1", 10}, {"wood_1", 6}, {"ore_1", 4}} {
		r = request(t, h, "POST", "/api/world/command", fmt.Sprintf(`{"type":"start","action_id":%q,"count":%d}`, job.id, job.count), cookie)
		if r.Code != 200 {
			t.Fatal("funding gather failed", r.Body.String())
		}
		*now = now.Add(120 * time.Second)
		if r = request(t, h, "GET", "/api/world", "", cookie); r.Code != 200 {
			t.Fatal("funding gather settlement failed", r.Body.String())
		}
	}
	r = request(t, h, "POST", "/api/world/command", `{"type":"homestead_upgrade","facility_id":"herb","expected_rank":0}`, cookie)
	var built game.WorldView
	json.Unmarshal(r.Body.Bytes(), &built)
	if r.Code != 200 || built.Homestead.Facilities["herb"].Rank != 1 || built.Player.Stones != 0 {
		t.Fatal("funded API build failed", r.Body.String())
	}
	r = request(t, h, "POST", "/api/world/command", `{"type":"homestead_focus","facility_id":"herb"}`, cookie)
	json.Unmarshal(r.Body.Bytes(), &built)
	if r.Code != 200 || built.Homestead.Active != "herb" {
		t.Fatal("API focus failed", r.Body.String())
	}
	if r = request(t, h, "POST", "/api/world/command", `{"type":"homestead_upgrade","facility_id":"herb","expected_rank":0}`, cookie); r.Code != 400 {
		t.Fatal("API stale build accepted", r.Body.String())
	}
	r = request(t, h, "GET", "/api/world", "", other)
	var v game.WorldView
	json.Unmarshal(r.Body.Bytes(), &v)
	if r.Code != 200 || v.Player.Homestead != nil || len(v.Homestead.Facilities) != 4 || v.Homestead.Facilities["herb"].CanUpgrade || v.Homestead.Facilities["herb"].CanFocus {
		t.Fatal("old character or authority inferred home state", r.Body.String())
	}
}
