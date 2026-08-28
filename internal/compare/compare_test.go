package compare

import (
	"github.com/tigusigalpa/pinecanary/internal/contract"
	"testing"
)

func obs(d, s, p string) contract.Observation {
	b := []byte(`{"schema":"pinecanary.observation.v1","strategy_version":"1","script_revision":"r","config":{"x":"1"},"symbol":"X","timeframe":"1","bar_open_ms":"1","bar_close_ms":"2","evaluated_at_ms":"2","decision":"` + d + `","signal":"` + s + `","price":"` + p + `","metrics":{"m":"1.00"}}`)
	o, e := contract.Decode(b, contract.DefaultLimits())
	if e != nil {
		panic(e)
	}
	return o
}
func TestVerdictClassifier(t *testing.T) {
	if Classify(obs("enter_long", "x", "1"), obs("enter_short", "x", "1")).Verdict != "direction_conflict" {
		t.Fatal("direction")
	}
	if Classify(obs("exit_long", "x", "1"), obs("enter_short", "x", "1")).Verdict != "decision_drift" {
		t.Fatal("drift")
	}
	if Classify(obs("enter_long", "x", "63842.70"), obs("enter_long", "x", "63842.7")).Verdict != "exact_match" {
		t.Fatal("raw formatting")
	}
}
