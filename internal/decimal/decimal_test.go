package decimal

import "testing"

func TestCanonicalization(t *testing.T) {
	for _, raw := range []string{"1", "1.0", "01.000"} {
		v, err := Parse(raw)
		if err != nil || v.Canonical != "1" {
			t.Fatalf("%q: %#v, %v", raw, v, err)
		}
	}
	for _, raw := range []string{"-0", "0", "0.000"} {
		v, _ := Parse(raw)
		if v.Canonical != "0" {
			t.Fatal(raw)
		}
	}
}

func TestMalformedRejected(t *testing.T) {
	for _, raw := range []string{"", " 1", "1 ", "1e2", ".1", "NaN", "Inf", "+1"} {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}
