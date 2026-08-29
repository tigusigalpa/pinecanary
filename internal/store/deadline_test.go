package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tigusigalpa/pinecanary/internal/contract"
	"github.com/tigusigalpa/pinecanary/internal/manifest"
)

func TestDeadlineMissingThenLateRevision(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.UnixMilli(1_000_000)
	s.now = func() time.Time { return now }
	if _, err = s.CreateProject(ctx, "p", "P"); err != nil {
		t.Fatal(err)
	}
	base := testVariant(t, ctx, s, "baseline", "1")
	candidate := testVariant(t, ctx, s, "candidate", "2")
	run, err := s.StartRun(ctx, "p", base.Name, candidate.Name, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	bo, body := testObservation(t, "1", "enter_long", "signal", "100.00")
	if _, _, err = s.InsertObservation(ctx, base, bo, body); err != nil {
		t.Fatal(err)
	}
	now = now.Add(1001 * time.Millisecond)
	if finalized, err := s.FinalizeDue(ctx); err != nil || finalized != 1 {
		t.Fatalf("finalized=%d err=%v", finalized, err)
	}
	diffs, err := s.ListDiffs(ctx, run.ID, "", 10)
	if err != nil || len(diffs) != 1 || diffs[0].Verdict != "missing_candidate_observation" {
		t.Fatalf("diffs=%+v err=%v", diffs, err)
	}
	co, candidateBody := testObservation(t, "2", "enter_long", "signal", "100.0")
	if _, _, err = s.InsertObservation(ctx, candidate, co, candidateBody); err != nil {
		t.Fatal(err)
	}
	diffs, err = s.ListDiffs(ctx, run.ID, "", 10)
	if err != nil || diffs[0].Verdict != "late_observation" {
		t.Fatalf("diffs=%+v err=%v", diffs, err)
	}
	var revisions int
	if err = s.db.QueryRow("SELECT COUNT(*) FROM comparison_revisions WHERE slot_id=?", diffs[0].SlotID).Scan(&revisions); err != nil || revisions != 2 {
		t.Fatalf("revisions=%d err=%v", revisions, err)
	}
}

func TestPairBeforeDeadlineIsRevisionOne(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.UnixMilli(1_000_000)
	s.now = func() time.Time { return now }
	if _, err = s.CreateProject(ctx, "p", "P"); err != nil {
		t.Fatal(err)
	}
	base := testVariant(t, ctx, s, "baseline", "1")
	candidate := testVariant(t, ctx, s, "candidate", "2")
	run, err := s.StartRun(ctx, "p", base.Name, candidate.Name, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	bo, body := testObservation(t, "1", "none", "none", "1.00")
	if _, _, err = s.InsertObservation(ctx, base, bo, body); err != nil {
		t.Fatal(err)
	}
	now = now.Add(500 * time.Millisecond)
	co, cbody := testObservation(t, "2", "none", "none", "1")
	if _, _, err = s.InsertObservation(ctx, candidate, co, cbody); err != nil {
		t.Fatal(err)
	}
	diffs, err := s.ListDiffs(ctx, run.ID, "", 10)
	if err != nil || len(diffs) != 1 || diffs[0].Verdict != "both_none" {
		t.Fatalf("diffs=%+v err=%v", diffs, err)
	}
	var revisions int
	if err = s.db.QueryRow("SELECT COUNT(*) FROM comparison_revisions WHERE slot_id=?", diffs[0].SlotID).Scan(&revisions); err != nil || revisions != 1 {
		t.Fatalf("revisions=%d err=%v", revisions, err)
	}
}
func testVariant(t *testing.T, ctx context.Context, s *Store, name, version string) Variant {
	t.Helper()
	m := manifest.Manifest{Schema: manifest.Schema, Project: "p", Variant: name, StrategyVersion: version, ScriptRevision: "r" + version, Inputs: map[string]string{"x": "1"}, ComparisonProfile: "default"}
	v, err := s.CreateVariant(ctx, "p", name, m, "hash")
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func testObservation(t *testing.T, version, decision, signal, price string) (contract.Observation, []byte) {
	t.Helper()
	body := []byte(fmt.Sprintf(`{"schema":"pinecanary.observation.v1","strategy_version":%q,"script_revision":%q,"config":{"x":"1"},"symbol":"X","timeframe":"1","bar_open_ms":"1","bar_close_ms":"2","evaluated_at_ms":"2","decision":%q,"signal":%q,"price":%q,"metrics":{"m":"1"}}`, version, "r"+version, decision, signal, price))
	o, err := contract.Decode(body, contract.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	return o, body
}
