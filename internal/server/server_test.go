package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database"
	"github.com/CodeMarco05/monopoly-backend/internal/auth"
	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
	"github.com/CodeMarco05/monopoly-backend/internal/config"
	"github.com/CodeMarco05/monopoly-backend/internal/handler"
	"github.com/CodeMarco05/monopoly-backend/internal/live"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// fakeAuth takes the user ID as token.
type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	id, err := uuid.Parse(token)
	if err != nil {
		return auth.Identity{}, auth.ErrInvalidToken
	}
	return auth.Identity{ID: id, Expires: time.Now().Add(time.Hour)}, nil
}

func (fakeAuth) Profile(context.Context, string, uuid.UUID) (auth.Profile, error) {
	return auth.Profile{Username: "player"}, nil
}

func TestPlayOverHTTP(t *testing.T) {
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	hub := live.NewHub()
	games := service.NewGames(db)
	games.OnChange = hub.Publish
	api := &handler.API{
		Auth: fakeAuth{}, Users: service.NewUsers(db), Maps: service.NewMaps(db), Games: games, Hub: hub,
	}
	srv := New(config.Config{CORSOrigins: []string{"http://app.test"}}, api)
	// Short timeouts prove that event streams outlive them.
	srv.ReadTimeout, srv.WriteTimeout = 2*time.Second, 2*time.Second
	ts := httptest.NewUnstartedServer(nil)
	ts.Config = srv
	ts.Start()
	defer ts.Close()

	owner, guest, stranger := uuid.NewString(), uuid.NewString(), uuid.NewString()
	call := func(user, method, path, body string, want int, into any) {
		t.Helper()
		req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if user != "" {
			req.Header.Set("Authorization", "Bearer "+user)
		}
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, want, raw)
		}
		if into != nil {
			if err := json.Unmarshal(raw, into); err != nil {
				t.Fatal(err)
			}
		}
	}

	call("", "GET", "/health", "", 200, nil)
	call("", "GET", "/games", "", 401, nil)
	call("junk", "GET", "/games", "", 401, nil)
	call(owner, "GET", "/me", "", 200, nil)

	playable := boardtest.Crossing()
	playable.Settings.LoansEnabled = true
	def, err := json.Marshal(playable)
	if err != nil {
		t.Fatal(err)
	}
	var m, game struct{ ID string }
	call(owner, "POST", "/maps", `{"name":"m","definition":`+string(def)+`}`, 201, &m)
	call(stranger, "GET", "/maps/"+m.ID, "", 404, nil)
	var form struct{ Settings []struct{ Key string } }
	call(owner, "GET", "/games/settings?map_id="+m.ID, "", 200, &form)
	if len(form.Settings) == 0 {
		t.Fatal("no settings described")
	}
	call(stranger, "GET", "/games/settings?map_id="+m.ID, "", 404, nil)
	call(owner, "POST", "/games", `{"name":"g","password":"pw","map_id":"`+m.ID+`"}`, 201, &game)
	g := "/games/" + game.ID
	call(stranger, "GET", g+"/events", "", 403, nil)
	call(guest, "POST", g+"/join", `{"password":"no"}`, 403, nil)

	// The owner watches the game while others act.
	req, err := http.NewRequest("GET", ts.URL+g+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+owner)
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	// next returns the data of the next event with this name.
	next := func(event string) string {
		t.Helper()
		found := false
		for lines.Scan() {
			line := lines.Text()
			if line == "event: "+event {
				found = true
			} else if data, ok := strings.CutPrefix(line, "data: "); ok && found {
				return data
			}
		}
		t.Fatalf("stream ended while waiting for %q: %v", event, lines.Err())
		return ""
	}
	next("game")
	time.Sleep(2500 * time.Millisecond) // longer than the timeouts

	call(guest, "POST", g+"/join", `{"password":"pw"}`, 204, nil)
	if data := next("game"); !strings.Contains(data, guest) {
		t.Fatalf("guest missing: %s", data)
	}
	call(owner, "POST", g+"/start", "", 204, nil)
	next("state")
	if data := next("options"); !strings.Contains(data, `"roll"`) {
		t.Fatalf("unexpected options: %s", data)
	}
	call(guest, "POST", g+"/actions", `{"base_version":1,"action":"roll"}`, 409, nil)
	call(owner, "POST", g+"/actions", `{"base_version":1,"action":"roll"}`, 200, nil)
	if data := next("state"); !strings.Contains(data, `"version":2`) {
		t.Fatalf("unexpected state: %s", data)
	}
	call(guest, "GET", g+"/replay", "", 200, nil)
	call(guest, "GET", g+"/ranking", "", 200, nil)
	var detail struct {
		Code string `json:"join_code"`
	}
	call(owner, "GET", g, "", 200, &detail)
	call(stranger, "GET", "/join/"+detail.Code, "", 200, nil)
	call(stranger, "POST", "/join/"+detail.Code, "", 409, nil) // already started
	call(stranger, "GET", "/join/WRONG", "", 404, nil)
	var quote struct{ Total int }
	call(guest, "GET", g+"/loans/quote?amount=100&rounds=2", "", 200, &quote)
	if quote.Total < 100 {
		t.Fatalf("unexpected quote: %+v", quote)
	}
	call(guest, "GET", g+"/loans/quote?amount=0&rounds=2", "", 400, nil)
	call(stranger, "GET", g+"/loans/quote?amount=1&rounds=2", "", 403, nil)
	var field struct{ Property struct{ Price, Rent int } }
	call(guest, "GET", g+"/fields/shop", "", 200, &field)
	if field.Property.Price != 100 || field.Property.Rent != 10 {
		t.Fatalf("unexpected field: %+v", field)
	}
	call(guest, "GET", g+"/fields/nope", "", 404, nil)
	call(stranger, "GET", g+"/fields/shop", "", 403, nil)

	// Only the owner can delete a game. Watchers are told.
	call(guest, "DELETE", g, "", 403, nil)
	call(owner, "DELETE", g, "", 204, nil)
	next("deleted")
	call(owner, "GET", g, "", 404, nil)
	call(owner, "DELETE", g, "", 404, nil)

	// Shutting down ends the stream instead of waiting for it.
	call(owner, "POST", "/games", `{"name":"g2","map_id":"`+m.ID+`"}`, 201, &game)
	req.URL.Path = "/games/" + game.ID + "/events"
	open, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer open.Body.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}
