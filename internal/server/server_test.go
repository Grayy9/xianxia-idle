package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"xianxia-idle/internal/content"
	"xianxia-idle/internal/game"
)

func testServer(t *testing.T) (http.Handler, *time.Time, string) {
	t.Helper()
	now := time.Date(2026, 10, 29, 8, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := game.Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return New(store, "../../web"), &now, path
}

func request(t *testing.T, handler http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}

func create(t *testing.T, handler http.Handler, name string) *http.Cookie {
	t.Helper()
	r := request(t, handler, http.MethodPost, "/api/create", `{"name":"`+name+`"}`, nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create %s: %d %s", name, r.Code, r.Body.String())
	}
	cookies := r.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatal("missing HttpOnly session")
	}
	return cookies[0]
}

func snapshot(t *testing.T, handler http.Handler, cookie *http.Cookie) game.Snapshot {
	t.Helper()
	r := request(t, handler, http.MethodGet, "/api/session", "", cookie)
	if r.Code != http.StatusOK {
		t.Fatalf("snapshot: %d %s", r.Code, r.Body.String())
	}
	var result game.Snapshot
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSessionAndOfflineRecovery(t *testing.T) {
	handler, now, path := testServer(t)
	if r := request(t, handler, http.MethodGet, "/api/session", "", nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized: %d", r.Code)
	}
	if r := request(t, handler, http.MethodPost, "/api/create", `{"name":"x"}`, nil); r.Code != http.StatusBadRequest {
		t.Fatalf("invalid name: %d", r.Code)
	}
	cookie := create(t, handler, "青玄")
	if r := request(t, handler, http.MethodPost, "/api/activity", `{"activity":"herb"}`, cookie); r.Code != http.StatusNoContent {
		t.Fatalf("activity: %d %s", r.Code, r.Body.String())
	}
	*now = now.Add(15 * time.Second)
	store, err := game.Open(path, func() time.Time { return *now })
	if err != nil {
		t.Fatal(err)
	}
	restarted := New(store, "../../web")
	if got := snapshot(t, restarted, cookie).Player.Herbs; got < 9 || got > 18 {
		t.Fatalf("restart herbs = %d", got)
	}
	other := create(t, restarted, "云岚")
	if got := snapshot(t, restarted, other).Player.Herbs; got != 0 {
		t.Fatalf("other player sees herbs = %d", got)
	}
}

func TestMarketAPIAndValidation(t *testing.T) {
	handler, now, _ := testServer(t)
	seller := create(t, handler, "青玄")
	buyer := create(t, handler, "云岚")
	request(t, handler, http.MethodPost, "/api/activity", `{"activity":"herb"}`, seller)
	*now = now.Add(20 * time.Second)
	r := request(t, handler, http.MethodPost, "/api/listings", `{"item":"herb","quantity":4,"price":3}`, seller)
	if r.Code != http.StatusCreated {
		t.Fatalf("list: %d %s", r.Code, r.Body.String())
	}
	var listing game.Listing
	if err := json.Unmarshal(r.Body.Bytes(), &listing); err != nil {
		t.Fatal(err)
	}
	if listing.ID == "" {
		t.Fatal("listing ID missing")
	}
	if r := request(t, handler, http.MethodPost, "/api/buy", `{"id":"`+listing.ID+`","quantity":2}`, buyer); r.Code != http.StatusNoContent {
		t.Fatalf("buy: %d %s", r.Code, r.Body.String())
	}
	if got := snapshot(t, handler, buyer).Player.Herbs; got != 2 {
		t.Fatalf("buyer herbs = %d", got)
	}
	if r := request(t, handler, http.MethodPost, "/api/buy", `{"id":"`+listing.ID+`","quantity":3}`, buyer); r.Code != http.StatusBadRequest {
		t.Fatalf("oversell: %d", r.Code)
	}
	if r := request(t, handler, http.MethodPost, "/api/cancel", `{"id":"`+listing.ID+`"}`, buyer); r.Code != http.StatusBadRequest {
		t.Fatalf("other cancel: %d", r.Code)
	}
	if r := request(t, handler, http.MethodPost, "/api/cancel", `{"id":"`+listing.ID+`"}`, seller); r.Code != http.StatusNoContent {
		t.Fatalf("cancel: %d", r.Code)
	}
	if r := request(t, handler, http.MethodPost, "/api/activity", `{"activity":"combat","extra":true}`, buyer); r.Code != http.StatusBadRequest {
		t.Fatalf("extra field: %d", r.Code)
	}
	if r := request(t, handler, http.MethodPost, "/api/craft", `{}`, nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized craft: %d", r.Code)
	}
}

func TestServesGamePage(t *testing.T) {
	handler, _, _ := testServer(t)
	r := request(t, handler, http.MethodGet, "/", "", nil)
	if r.Code != http.StatusOK || r.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("game page unavailable: %d %q", r.Code, r.Header().Get("Content-Type"))
	}
}
func TestLiveWorldAPI(t *testing.T) {
	h, now, _ := testServer(t)
	if r := request(t, h, "GET", "/api/world", "", nil); r.Code != 401 {
		t.Fatal(r.Code)
	}
	cookie := create(t, h, "实装测试")
	r := request(t, h, "GET", "/api/catalog", "", nil)
	if r.Code != 200 || !bytes.Contains(r.Body.Bytes(), []byte(`"monsters"`)) {
		t.Fatal(r.Code)
	}
	r = request(t, h, "POST", "/api/world/command", `{"type":"start","action_id":"herb_1","count":1}`, cookie)
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	*now = now.Add(6 * time.Second)
	r = request(t, h, "GET", "/api/world", "", cookie)
	var v game.WorldView
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.Player.Inventory["herb"] < 3 || v.Player.Seed != "" {
		t.Fatal(r.Body.String())
	}
	r = request(t, h, "GET", "/", "", nil)
	if !bytes.Contains(r.Body.Bytes(), []byte("play.js")) {
		t.Fatal("root is not live UI")
	}
}

func TestJourneyAPIUsesSessionAndReturnsAuthoritativeClaims(t *testing.T) {
	h, now, _ := testServer(t)
	r := request(t, h, "GET", "/api/catalog", "", nil)
	var catalog content.Catalog
	if err := json.Unmarshal(r.Body.Bytes(), &catalog); err != nil || len(catalog.Journeys) != 21 {
		t.Fatal("catalog must expose all journeys", err, r.Code)
	}
	if r := request(t, h, "POST", "/api/world/command", `{"type":"journey_claim","journey_id":"gather_1"}`, nil); r.Code != 401 {
		t.Fatal("claim accepted without session", r.Code)
	}
	cookie := create(t, h, "历程接口")
	other := create(t, h, "另一道友")
	if r := request(t, h, "POST", "/api/world/command", `{"type":"start","action_id":"herb_1","count":20}`, cookie); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	*now = now.Add(120 * time.Second)
	r = request(t, h, "POST", "/api/world/command", `{"type":"journey_claim","journey_id":"gather_1"}`, cookie)
	var view game.WorldView
	if err := json.Unmarshal(r.Body.Bytes(), &view); err != nil || r.Code != 200 {
		t.Fatal("claim endpoint failed", err, r.Code, r.Body.String())
	}
	if view.Player.Stones != 30 || view.Player.Cultivation != 5 || !view.Journeys["gather_1"].Claimed || view.Journeys["gather_1"].Ready {
		t.Fatal("claim response omitted committed resources or eligibility", r.Body.String())
	}
	if r := request(t, h, "POST", "/api/world/command", `{"type":"journey_claim","journey_id":"gather_1"}`, cookie); r.Code != 400 {
		t.Fatal("repeated claim accepted", r.Code)
	}
	r = request(t, h, "GET", "/api/world", "", other)
	if err := json.Unmarshal(r.Body.Bytes(), &view); err != nil || r.Code != 200 {
		t.Fatal(err, r.Code)
	}
	if view.Player.Stones != 20 || view.Journeys["gather_1"].Progress != 0 || view.Journeys["gather_1"].Claimed {
		t.Fatal("journey state leaked to another character", r.Body.String())
	}
}
