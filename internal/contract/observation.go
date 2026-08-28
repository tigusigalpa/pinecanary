package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/tigusigalpa/pinecanary/internal/decimal"
)

const Schema = "pinecanary.observation.v1"

type Limits struct{ MaxConfigFields, MaxMetrics, MaxKeyChars, MaxValueChars int }

func DefaultLimits() Limits { return Limits{32, 32, 64, 128} }

type Observation struct {
	Schema                         string                   `json:"schema"`
	StrategyVersion                string                   `json:"strategy_version"`
	ScriptRevision                 string                   `json:"script_revision"`
	Config                         map[string]string        `json:"config"`
	Symbol                         string                   `json:"symbol"`
	Timeframe                      string                   `json:"timeframe"`
	BarOpenMS                      string                   `json:"bar_open_ms"`
	BarCloseMS                     string                   `json:"bar_close_ms"`
	EvaluatedAtMS                  string                   `json:"evaluated_at_ms"`
	Decision                       string                   `json:"decision"`
	Signal                         string                   `json:"signal"`
	Price                          string                   `json:"price"`
	Metrics                        map[string]string        `json:"metrics"`
	BarOpen, BarClose, EvaluatedAt int64                    `json:"-"`
	PriceValue                     decimal.Value            `json:"-"`
	MetricValues                   map[string]decimal.Value `json:"-"`
}

var decisions = map[string]bool{"none": true, "enter_long": true, "enter_short": true, "exit_long": true, "exit_short": true}

func ValidDecision(s string) bool { return decisions[s] }

func Decode(data []byte, limits Limits) (Observation, error) {
	var o Observation
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&o); err != nil {
		return o, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return o, fmt.Errorf("trailing JSON")
	}
	if o.Schema != Schema || o.StrategyVersion == "" || o.ScriptRevision == "" || o.Symbol == "" || o.Timeframe == "" || o.Signal == "" || o.Price == "" {
		return o, fmt.Errorf("missing required field")
	}
	o.Symbol = strings.ToUpper(o.Symbol)
	if !ValidDecision(o.Decision) {
		return o, fmt.Errorf("unsupported decision")
	}
	if (o.Decision == "none") != (o.Signal == "none") {
		return o, fmt.Errorf("none decision and signal must agree")
	}
	if err := validateMap(o.Config, limits.MaxConfigFields, limits); err != nil {
		return o, fmt.Errorf("config: %w", err)
	}
	if o.Metrics == nil {
		o.Metrics = map[string]string{}
	}
	if err := validateMap(o.Metrics, limits.MaxMetrics, limits); err != nil {
		return o, fmt.Errorf("metrics: %w", err)
	}
	var err error
	if o.BarOpen, err = parseMS(o.BarOpenMS); err != nil {
		return o, fmt.Errorf("bar_open_ms: %w", err)
	}
	if o.BarClose, err = parseMS(o.BarCloseMS); err != nil {
		return o, fmt.Errorf("bar_close_ms: %w", err)
	}
	if o.EvaluatedAt, err = parseMS(o.EvaluatedAtMS); err != nil {
		return o, fmt.Errorf("evaluated_at_ms: %w", err)
	}
	if o.BarClose <= o.BarOpen {
		return o, fmt.Errorf("bar_close_ms must be later than bar_open_ms")
	}
	if o.PriceValue, err = decimal.Parse(o.Price); err != nil {
		return o, fmt.Errorf("price: %w", err)
	}
	o.MetricValues = make(map[string]decimal.Value, len(o.Metrics))
	for k, raw := range o.Metrics {
		v, e := decimal.Parse(raw)
		if e != nil {
			return o, fmt.Errorf("metrics.%s: %w", k, e)
		}
		o.MetricValues[k] = v
	}
	return o, nil
}
func parseMS(s string) (int64, error) {
	if s == "" || strings.TrimSpace(s) != s {
		return 0, fmt.Errorf("must be an integer string")
	}
	return strconv.ParseInt(s, 10, 64)
}
func validateMap(m map[string]string, max int, l Limits) error {
	if len(m) == 0 || len(m) > max {
		return fmt.Errorf("requires 1..%d fields", max)
	}
	for k, v := range m {
		if k == "" || len(k) > l.MaxKeyChars || v == "" || len(v) > l.MaxValueChars {
			return fmt.Errorf("invalid key or value length")
		}
	}
	return nil
}
