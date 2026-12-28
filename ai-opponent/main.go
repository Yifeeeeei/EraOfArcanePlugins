package main

import (
	_ "embed"
	"encoding/json"
	"eraofarcane/game"
	"flag"
	"github.com/Yifeeeeei/EraOfArcanePlugins/ai-opponent/bot"
	"log"
	"net/http"
	"time"
)

//go:embed catalog.json
var catalog []byte

const version = "1.0.0"

type request struct {
	Version     string
	Profile     string
	Revision    uint64
	Observation game.DecisionObservation
	Memory      bot.Memory
	Rejected    *game.ActionMessage
}

func routes() http.Handler {
	var opponents []map[string]string
	if err := json.Unmarshal(catalog, &opponents); err != nil {
		panic(err)
	}
	for _, o := range opponents {
		p, err := bot.LookupProfile(o["id"])
		if err != nil {
			panic(err)
		}
		o["deck_code"], o["deck_revision"] = p.DeckCode, p.DeckRevision
	}
	mux := http.NewServeMux()
	get := func(path string, body any) {
		data, err := json.Marshal(body)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET /v1/"+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write(data)
		})
	}
	get("health", map[string]bool{"ok": true})
	get("manifest", map[string]any{"id": "official-ai", "version": version, "protocol": 1, "capabilities": []any{map[string]any{"type": "ai-opponent", "version": 1, "balance_versions": []string{"1.0"}}}})
	get("ai/opponents", opponents)
	mux.HandleFunc("POST /v1/ai/decide", func(w http.ResponseWriter, r *http.Request) {
		var q request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&q); err != nil || q.Profile == "" || q.Version != version {
			http.Error(w, "bad request", 400)
			return
		}
		policy, err := bot.NewForProfile(q.Profile)
		if err != nil {
			http.Error(w, "unknown profile", 400)
			return
		}
		policy.Restore(q.Memory, q.Rejected)
		decision, act, err := policy.Next(q.Observation)
		if err != nil {
			http.Error(w, "invalid observation", 422)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		out := map[string]any{"revision": q.Revision, "version": version}
		if act {
			out["action"] = decision.Action
			out["memory"] = policy.Checkpoint()
		}
		json.NewEncoder(w).Encode(out)
	})
	return mux
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9123", "private listen address")
	flag.Parse()
	srv := http.Server{Addr: *addr, Handler: routes(), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
