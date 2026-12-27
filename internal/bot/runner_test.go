package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database"
	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/auth"
	"github.com/CodeMarco05/monopoly-backend/internal/config"
	"github.com/CodeMarco05/monopoly-backend/internal/handler"
	"github.com/CodeMarco05/monopoly-backend/internal/live"
	"github.com/CodeMarco05/monopoly-backend/internal/server"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

type login struct{ id uuid.UUID }

func (l login) Authenticate(context.Context, string) (auth.Identity, error) {
	return auth.Identity{ID: l.id, Expires: time.Now().Add(time.Hour)}, nil
}

func (login) Profile(context.Context, string, uuid.UUID) (auth.Profile, error) {
	return auth.Profile{Username: "human"}, nil
}

// A human and two bots play on the real server.
func TestBotsInARunningGame(t *testing.T) {
	ctx := t.Context()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	human := uuid.New()
	if _, err := sqlc.New(db).UpsertUser(ctx, sqlc.UpsertUserParams{ID: human, Username: "human"}); err != nil {
		t.Fatal(err)
	}
	maps, games := service.NewMaps(db), service.NewGames(db)
	if err := maps.SeedPresets(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := maps.List(ctx, human)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(ctx, db, games, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	games.OnChange = runner.Notify

	api := &handler.API{Auth: login{human}, Users: service.NewUsers(db), Maps: maps, Games: games, Hub: live.NewHub()}
	h := server.New(config.Config{}, api, runner.Routes()).Handler
	call := func(method, path, body string, want int, into any) {
		t.Helper()
		res := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer test")
		h.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.Code, want, res.Body)
		}
		if into != nil {
			if err := json.Unmarshal(res.Body.Bytes(), into); err != nil {
				t.Fatal(err)
			}
		}
	}

	game, err := games.Create(ctx, human, service.NewGame{Name: "g", MapID: list[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	path := "/games/" + game.ID.String() + "/bots"
	var added struct{ ID uuid.UUID }
	call("GET", "/bots", "", 200, nil)
	call("POST", path, `{"personality":"nobody"}`, 400, nil)
	call("POST", path, `{"personality":"balanced"}`, 201, &added)
	first := added.ID
	call("DELETE", path+"/"+first.String(), "", 204, nil)
	call("DELETE", path+"/"+human.String(), "", 404, nil)
	call("POST", path, `{"personality":"balanced"}`, 201, &added)
	call("POST", path, `{"personality":"balanced"}`, 201, &added)
	if err := games.Start(ctx, game.ID, human); err != nil {
		t.Fatal(err)
	}
	call("POST", path, `{"personality":"cautious"}`, 409, nil)

	deadline := time.Now().Add(60 * time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatal("the game does not progress")
		}
		snapshot, err := games.Snapshot(ctx, game.ID)
		if err != nil {
			t.Fatal(err)
		}
		if snapshot.State.Turn > 45 {
			break
		}
		// The human buys everything.
		_, options, err := games.Options(ctx, game.ID, human)
		if err != nil {
			t.Fatal(err)
		}
		move, ok := greedy(options)
		if !ok {
			time.Sleep(2 * time.Millisecond)
			continue
		}
		var params json.RawMessage
		if move.Params != nil {
			params, _ = json.Marshal(move.Params)
		}
		_, err = games.Act(ctx, game.ID, human, service.Move{BaseVersion: snapshot.Version, Action: move.Action, Params: params})
		if err != nil && !errors.Is(err, service.ErrVersionConflict) {
			t.Fatalf("%s: %v", move.Action, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
}
