package contract

import "testing"

const valid = `{"schema":"pinecanary.observation.v1","strategy_version":"1","script_revision":"r","config":{"x":"1"},"symbol":"binance:btcusdt","timeframe":"5","bar_open_ms":"1","bar_close_ms":"2","evaluated_at_ms":"2","decision":"none","signal":"none","price":"1.0","metrics":{"m":"2.00"}}`

func TestStrictDecodeAndTime(t *testing.T) {
	o, err := Decode([]byte(valid), DefaultLimits())
	if err != nil || o.Symbol != "BINANCE:BTCUSDT" {
		t.Fatalf("%+v %v", o, err)
	}
	if _, err = Decode([]byte(valid[:len(valid)-1]+`,"extra":1}`), DefaultLimits()); err == nil {
		t.Fatal("unknown field")
	}
}
func TestDecisionAndNoneConsistency(t *testing.T) {
	if _, err := Decode([]byte(`{"schema":"pinecanary.observation.v1","strategy_version":"1","script_revision":"r","config":{"x":"1"},"symbol":"X","timeframe":"1","bar_open_ms":"2","bar_close_ms":"1","evaluated_at_ms":"2","decision":"none","signal":"x","price":"1"}`), DefaultLimits()); err == nil {
		t.Fatal("bad observation")
	}
	if ValidDecision("buy") {
		t.Fatal("invalid decision")
	}
}
