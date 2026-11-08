package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"xianxia-idle/internal/content"
	"xianxia-idle/internal/game"
	"xianxia-idle/internal/realm"
)

const cookieName = "xiantu_session"

func New(store *game.Store, webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ui-preview.html", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusTemporaryRedirect) })
	mux.HandleFunc("GET /api/catalog", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, content.Data()) })
	mux.HandleFunc("GET /api/world", func(w http.ResponseWriter, r *http.Request) {
		v, err := store.World(sessionToken(r))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, v)
	})
	mux.HandleFunc("POST /api/world/command", func(w http.ResponseWriter, r *http.Request) {
		var c realm.Cmd
		if err := decodeJSON(r, &c); err != nil {
			writeError(w, err)
			return
		}
		v, err := store.WorldCommand(sessionToken(r), c)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, v)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, webDir+"/play.html") })
	mux.HandleFunc("GET /index.html", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusTemporaryRedirect) })
	mux.HandleFunc("GET /api/session", func(w http.ResponseWriter, r *http.Request) {
		token := sessionToken(r)
		snapshot, err := store.Snapshot(token)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snapshot)
	})
	mux.HandleFunc("POST /api/create", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, err)
			return
		}
		token, err := store.CreatePlayer(body.Name)
		if err != nil {
			writeError(w, err)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: cookieName, Value: token, Path: "/", MaxAge: 365 * 24 * 60 * 60,
			HttpOnly: true, SameSite: http.SameSiteStrictMode,
		})
		writeJSON(w, http.StatusCreated, map[string]string{"name": body.Name})
	})
	mux.HandleFunc("POST /api/activity", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Activity string `json:"activity"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, err)
			return
		}
		if err := store.SetActivity(sessionToken(r), body.Activity); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/craft", func(w http.ResponseWriter, r *http.Request) {
		if err := store.CraftPill(sessionToken(r)); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/use", func(w http.ResponseWriter, r *http.Request) {
		if err := store.UsePill(sessionToken(r)); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/listings", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Item     string `json:"item"`
			Quantity int64  `json:"quantity"`
			Price    int64  `json:"price"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, err)
			return
		}
		listing, err := store.ListItem(sessionToken(r), body.Item, body.Quantity, body.Price)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, listing)
	})
	mux.HandleFunc("POST /api/buy", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID       string `json:"id"`
			Quantity int64  `json:"quantity"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, err)
			return
		}
		if err := store.Buy(sessionToken(r), body.ID, body.Quantity); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/cancel", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, err)
			return
		}
		if err := store.Cancel(sessionToken(r), body.ID); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func decodeJSON(r *http.Request, target any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return game.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, 4097))
	if err != nil || len(data) > 4096 {
		return game.ErrInvalid
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return game.ErrInvalid
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return game.ErrInvalid
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "服务器暂时无法完成操作"
	if errors.Is(err, game.ErrNoPlayer) {
		status, message = http.StatusUnauthorized, err.Error()
	}
	if errors.Is(err, game.ErrInvalid) {
		status, message = http.StatusBadRequest, err.Error()
	}
	writeJSON(w, status, map[string]string{"error": message})
}
