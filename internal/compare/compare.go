package compare

import (
	"encoding/json"
	"sort"

	"github.com/tigusigalpa/pinecanary/internal/contract"
)

type Descriptor struct{ Intent, SourceSide, TargetSide string }

var descriptors = map[string]Descriptor{
	"none": {"hold", "any", "unchanged"}, "enter_long": {"enter", "flat_or_unknown", "long"}, "enter_short": {"enter", "flat_or_unknown", "short"}, "exit_long": {"exit", "long", "flat"}, "exit_short": {"exit", "short", "flat"},
}

type Result struct {
	Verdict string
	Detail  json.RawMessage
}

func Classify(base, candidate contract.Observation) Result {
	verdict := ""
	switch {
	case base.Decision == "none" && candidate.Decision == "none":
		verdict = "both_none"
	case base.Decision != "none" && candidate.Decision == "none":
		verdict = "baseline_signal_only"
	case base.Decision == "none" && candidate.Decision != "none":
		verdict = "candidate_signal_only"
	case descriptors[base.Decision].TargetSide == "long" && descriptors[candidate.Decision].TargetSide == "short":
		verdict = "direction_conflict"
	case base.Decision != candidate.Decision:
		verdict = "decision_drift"
	case base.Signal != candidate.Signal:
		verdict = "signal_code_drift"
	case !numericEqual(base, candidate):
		verdict = "metric_drift"
	default:
		verdict = "exact_match"
	}
	detail, _ := json.Marshal(map[string]any{"baseline": map[string]any{"decision": base.Decision, "signal": base.Signal, "price_raw": base.Price, "price_canonical": base.PriceValue.Canonical}, "candidate": map[string]any{"decision": candidate.Decision, "signal": candidate.Signal, "price_raw": candidate.Price, "price_canonical": candidate.PriceValue.Canonical}})
	return Result{verdict, detail}
}
func numericEqual(a, b contract.Observation) bool {
	if a.PriceValue.Rational.Cmp(b.PriceValue.Rational) != 0 || len(a.MetricValues) != len(b.MetricValues) {
		return false
	}
	keys := make([]string, 0, len(a.MetricValues))
	for k := range a.MetricValues {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := b.MetricValues[k]
		if !ok || a.MetricValues[k].Rational.Cmp(v.Rational) != 0 {
			return false
		}
	}
	return true
}
