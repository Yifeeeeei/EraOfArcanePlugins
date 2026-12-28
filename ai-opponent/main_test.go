package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"eraofarcane/cards"
	"eraofarcane/game"
	"eraofarcane/model"
	"github.com/Yifeeeeei/EraOfArcanePlugins/ai-opponent/bot"
)

// Round-trip the wire protocol (including state checkpoints), rather than
// exercising only the in-process policies.
func TestWireMatch(t *testing.T) {
	if err := cards.LoadCards(); err != nil {
		t.Fatal(err)
	}
	game.SetCardDB(cards.PlayableCardDB)
	game.RegisterAllCardEffects()
	handler := routes()
	for _, ids := range [][]string{{bot.ProfileID, bot.ThunderlightProfileID}, {bot.DawnProfileID, bot.RedMoonProfileID, bot.DreamWaterProfileID, bot.CorrosionProfileID}} {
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
