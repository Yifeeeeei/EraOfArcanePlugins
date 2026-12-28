package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"eraofarcane/cards"
	"eraofarcane/game"
	"eraofarcane/model"
	"github.com/Yifeeeeei/EraOfArcanePlugins/ai-opponent/bot"
)

// Check the public listing against the same pinned recipes as the policies.
// The host uses the hero to admit the seat and the recipe for deck ratings.
func TestOpponentCatalog(t *testing.T) {
	raw, err := os.ReadFile("bot/testdata/preconstructed-decks.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Revision string
		Decks    []struct{ ID, DeckCode string }
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	recipes := map[string]string{}
	for _, d := range snapshot.Decks {
		recipes[d.ID] = d.DeckCode
	}
	handler := routes()
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/ai/opponents", nil))
	var rows []map[string]string
	profiles := bot.Profiles()
	if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &rows) != nil || len(rows) != len(profiles) {
		t.Fatalf("catalog has %d entries for %d policies (HTTP %d)", len(rows), len(profiles), res.Code)
	}
	for i, p := range profiles {
		row := rows[i]
		if row["id"] != p.ID || row["name"] != p.Name || row["description"] == "" ||
			row["deck_revision"] != snapshot.Revision || row["deck_code"] != p.DeckCode ||
			recipes[row["recipe"]] != p.DeckCode || !strings.HasPrefix(p.DeckCode, row["heroNumber"]+" //") {
			t.Errorf("incorrect catalog entry %d for %s", i, p.ID)
		}
		if p.ID == bot.TournamentFireProfileID && !strings.Contains(row["title"], "超科") {
			t.Error("missing champion credit")
		}
	}
}

// Mirror the host's v1 redaction. Player and area choices must use stable
// IDs, owners and positions even when their display labels are absent.
func redactView(v any) {
	switch x := v.(type) {
	case map[string]any:
		delete(x, "game_id")
		delete(x, "player_name")
		if x["zone"] == "player" || x["zone"] == "area" {
			delete(x, "name")
		}
		for _, child := range x {
			redactView(child)
		}
	case []any:
		for _, child := range x {
			redactView(child)
		}
	}
}

// Round-trip the wire protocol (including state checkpoints), rather than
// exercising only the in-process policies.
func TestWireMatch(t *testing.T) {
	if err := cards.LoadCards(); err != nil {
		t.Fatal(err)
	}
	game.SetCardDB(cards.PlayableCardDB)
	game.RegisterAllCardEffects()
	handler := routes()
	for _, ids := range [][]string{
		{bot.ProfileID, bot.ThunderlightProfileID},
		{bot.DawnProfileID, bot.RedMoonProfileID, bot.DreamWaterProfileID, bot.CorrosionProfileID},
		{bot.AirAggroProfileID, bot.DawnProfileID},
		{bot.BigEarthProfileID, bot.TournamentFireProfileID},
		{bot.AirAggroProfileID, bot.DawnProfileID, bot.BigEarthProfileID, bot.TournamentFireProfileID},
	} {
		seats := [4]game.MatchSeat{}
		memory := [4]json.RawMessage{}
		for i, id := range ids {
			p, err := bot.LookupProfile(id)
			if err != nil {
				t.Fatal(err)
			}
			deck, err := model.ParseDeckCode(p.DeckCode)
			if err != nil {
				t.Fatal(err)
			}
			seats[i] = game.MatchSeat{Deck: deck, Name: p.Name, IsBot: true, Enhancement: bot.EnhancementForProfile(id), DreamWaterChallenge: id == bot.DreamWaterProfileID}
		}
		e := game.NewEngineWithSeed("test", nil, 42)
		var err error
		if len(ids) == 2 {
			err = e.SetupDuelGame([2]game.MatchSeat(seats[:2]), 0)
		} else {
			err = e.SetupTeamGame(seats, 0)
		}
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; e.State.Phase != game.PhaseGameOver; step++ {
			if step > 1600 {
				t.Fatal("match stalled")
			}
			moved := false
			for i, id := range ids {
				obs, err := e.ObserveDecision(i)
				if err != nil {
					t.Fatal(err)
				}
				var view map[string]any
				if err := json.Unmarshal(obs.State, &view); err != nil {
					t.Fatal(err)
				}
				redactView(view)
				obs.State, err = json.Marshal(view)
				if err != nil {
					t.Fatal(err)
				}
				rev := e.ClockState().Revision
				body, err := json.Marshal(map[string]any{"version": version, "profile": id, "revision": rev, "observation": obs, "memory": memory[i]})
				if err != nil {
					t.Fatal(err)
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/v1/ai/decide", bytes.NewReader(body)))
				var reply struct {
					Action   *game.ActionMessage
					Revision uint64
					Memory   json.RawMessage
					Version  string
				}
				if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &reply) != nil || reply.Revision != rev || reply.Version != version {
					t.Fatalf("invalid response: %d", res.Code)
				}
				if reply.Action == nil {
					continue
				}
				if len(reply.Memory) == 0 || len(reply.Memory) > 65536 {
					t.Fatalf("profile %s step %d: invalid checkpoint size %d", id, step, len(reply.Memory))
				}
				if err = e.HandleAction(i, *reply.Action); err != nil {
					t.Fatalf("seat %d step %d: %s: %v", i, step, reply.Action.Action, err)
				}
				memory[i] = reply.Memory
				moved = true
				break
			}
			if !moved {
				t.Fatalf("no move at step %d", step)
			}
		}
	}
}
