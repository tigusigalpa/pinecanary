package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tigusigalpa/pinecanary/internal/auth"
	"github.com/tigusigalpa/pinecanary/internal/contract"
	"github.com/tigusigalpa/pinecanary/internal/manifest"
	"github.com/tigusigalpa/pinecanary/internal/store"
)

func TestCompletePathBothArrivalOrders(t *testing.T) {
	for _, candidateFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "baseline_first", true: "candidate_first"}[candidateFirst], func(t *testing.T) {
			s, err := store.Open(filepath.Join(t.TempDir(), "pinecanary.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			if _, err = s.CreateProject(ctx, "ema-cross", "EMA Cross"); err != nil {
				t.Fatal(err)
			}
			base, baseToken := createVariant(t, ctx, s, "baseline", "1.0.0", "git:base")
			candidate, candidateToken := createVariant(t, ctx, s, "candidate", "2.0.0", "git:candidate")
			if _, err = s.StartRun(ctx, "ema-cross", base.Name, candidate.Name, 0); err != nil {
				t.Fatal(err)
			}
			h := Server{Store: s, MaxBodyBytes: 65536, Limits: contract.DefaultLimits()}.Handler()
			post := func(v store.Variant, token, version, revision, decision, signal, price string) {
				body := observation(version, revision, decision, signal, price)
				r := httptest.NewRequest(http.MethodPost, "/v1/ingest/"+v.ID+"/"+token, body)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != 202 {
					t.Fatalf("POST %s: %d %s", v.Name, w.Code, w.Body.String())
				}
			}
			if candidateFirst {
				post(candidate, candidateToken, "2.0.0", "git:candidate", "enter_long", "ema_up", "63842.7")
				post(base, baseToken, "1.0.0", "git:base", "enter_long", "ema_up", "63842.70")
			} else {
				post(base, baseToken, "1.0.0", "git:base", "enter_long", "ema_up", "63842.70")
				post(candidate, candidateToken, "2.0.0", "git:candidate", "enter_long", "ema_up", "63842.7")
			}
			diffs, err := s.ListDiffs(ctx, "latest", "", 10)
			if err != nil || len(diffs) != 1 || diffs[0].Verdict != "exact_match" {
				t.Fatalf("diffs=%+v err=%v", diffs, err)
			}
			// Identical duplicate is accepted and remains one observation.
			post(base, baseToken, "1.0.0", "git:base", "enter_long", "ema_up", "63842.70")
			// Same logical key with a different payload is a conflict.
			r := httptest.NewRequest(http.MethodPost, "/v1/ingest/"+base.ID+"/"+baseToken, observation("1.0.0", "git:base", "enter_long", "ema_up", "999"))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 409 {
				t.Fatalf("conflict status=%d", w.Code)
			}
		})
	}
}
func createVariant(t *testing.T, ctx context.Context, s *store.Store, name, version, revision string) (store.Variant, string) {
	t.Helper()
	token, hash, err := auth.Generate()
	if err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Schema: manifest.Schema, Project: "ema-cross", Variant: name, StrategyVersion: version, ScriptRevision: revision, Inputs: map[string]string{"fast_length": "9", "slow_length": "21", "confirmation": "bar_close"}, ComparisonProfile: "default"}
	v, err := s.CreateVariant(ctx, "ema-cross", name, m, hash)
	if err != nil {
		t.Fatal(err)
	}
	return v, token
}
func observation(version, revision, decision, signal, price string) *strings.Reader {
	payload := map[string]any{"schema": "pinecanary.observation.v1", "strategy_version": version, "script_revision": revision, "config": map[string]string{"fast_length": "9", "slow_length": "21", "confirmation": "bar_close"}, "symbol": "BINANCE:BTCUSDT", "timeframe": "5", "bar_open_ms": "1787932800000", "bar_close_ms": "1787933100000", "evaluated_at_ms": "1787933100421", "decision": decision, "signal": signal, "price": price, "metrics": map[string]string{"fast_ema": "63810.52", "slow_ema": "63798.11"}}
	b, _ := json.Marshal(payload)
	return strings.NewReader(string(b))
}
