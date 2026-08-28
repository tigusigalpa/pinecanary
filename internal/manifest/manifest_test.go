package manifest

import "testing"

func TestStrictAndStableHash(t *testing.T) {
	if _, err := Decode([]byte(`{"schema":"pinecanary.manifest.v1","project":"p","variant":"v","strategy_version":"1","script_revision":"r","inputs":{"a":"1"},"extra":true}`)); err == nil {
		t.Fatal("unknown field accepted")
	}
	a, _ := ConfigHash(map[string]string{"b": "2", "a": "1"})
	b, _ := ConfigHash(map[string]string{"a": "1", "b": "2"})
	if a != b {
		t.Fatal("unstable hash")
	}
}
