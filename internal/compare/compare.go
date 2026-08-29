package compare

import (
	"encoding/json"
	"math/big"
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
	return ClassifyWithProfile(base, candidate, Profile{})
}
func ClassifyWithProfile(base, candidate contract.Observation, profile Profile) Result {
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
	case numericEqual(base, candidate, profile):
		verdict = "exact_match"
	case numericWithinTolerance(base, candidate, profile):
		verdict = "semantic_match"
	default:
		verdict = "metric_drift"
	}
	detail, _ := json.Marshal(map[string]any{"baseline": map[string]any{"decision": base.Decision, "signal": base.Signal, "price_raw": base.Price, "price_canonical": base.PriceValue.Canonical}, "candidate": map[string]any{"decision": candidate.Decision, "signal": candidate.Signal, "price_raw": candidate.Price, "price_canonical": candidate.PriceValue.Canonical}})
	return Result{verdict, detail}
}
func numericEqual(a, b contract.Observation, profile Profile) bool {
	if a.PriceValue.Rational.Cmp(b.PriceValue.Rational) != 0 {
		return false
	}
	return metricsMatch(a, b, profile, func(a, b *big.Rat) bool { return a.Cmp(b) == 0 })
}
func numericWithinTolerance(a, b contract.Observation, profile Profile) bool {
	t, err := profile.tolerances()
	if err != nil {
		return false
	}
	if t.absolute == nil && t.relative == nil && t.priceBPS == nil {
		return false
	}
	if !within(a.PriceValue.Rational, b.PriceValue.Rational, t, true) {
		return false
	}
	return metricsMatch(a, b, profile, func(x, y *big.Rat) bool { return within(x, y, t, false) })
}
func metricsMatch(a, b contract.Observation, profile Profile, compare func(*big.Rat, *big.Rat) bool) bool {
	ignored := map[string]bool{}
	for _, key := range profile.IgnoredMetrics {
		ignored[key] = true
	}
	countA, countB := 0, 0
	for k := range a.MetricValues {
		if !ignored[k] {
			countA++
		}
	}
	for k := range b.MetricValues {
		if !ignored[k] {
			countB++
		}
	}
	if countA != countB {
		return false
	}
	keys := make([]string, 0, len(a.MetricValues))
	for k := range a.MetricValues {
		if !ignored[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := b.MetricValues[k]
		if !ok || !compare(a.MetricValues[k].Rational, v.Rational) {
			return false
		}
	}
	return true
}
func within(a, b *big.Rat, t tolerances, isPrice bool) bool {
	diff := new(big.Rat).Sub(a, b)
	if diff.Sign() < 0 {
		diff.Neg(diff)
	}
	if diff.Sign() == 0 {
		return true
	}
	if t.absolute != nil && diff.Cmp(t.absolute) <= 0 {
		return true
	}
	basis := a
	if basis.Sign() < 0 {
		basis = new(big.Rat).Neg(basis)
	}
	if basis.Sign() == 0 {
		return false
	}
	if t.relative != nil {
		limit := new(big.Rat).Mul(basis, t.relative)
		limit.Quo(limit, big.NewRat(100, 1))
		if diff.Cmp(limit) <= 0 {
			return true
		}
	}
	if isPrice && t.priceBPS != nil {
		limit := new(big.Rat).Mul(basis, t.priceBPS)
		limit.Quo(limit, big.NewRat(10000, 1))
		if diff.Cmp(limit) <= 0 {
			return true
		}
	}
	return false
}
