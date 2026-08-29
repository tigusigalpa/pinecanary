package compare

import "testing"

func TestProfileTolerances(t *testing.T) {
	base := obs("enter_long", "x", "100.00")
	candidate := obs("enter_long", "x", "100.05")
	if got := ClassifyWithProfile(base, candidate, Profile{AbsoluteTolerance: "0.1"}).Verdict; got != "semantic_match" {
		t.Fatalf("got %s", got)
	}
	if got := ClassifyWithProfile(base, candidate, Profile{PriceBasisPoints: "4"}).Verdict; got != "metric_drift" {
		t.Fatalf("got %s", got)
	}
	if got := ClassifyWithProfile(base, candidate, Profile{PriceBasisPoints: "5"}).Verdict; got != "semantic_match" {
		t.Fatalf("got %s", got)
	}
}

func TestLoadProfiles(t *testing.T) {
	profiles, err := LoadProfiles([]byte("profiles:\n  exact: {}\n  tolerant:\n    absolute_tolerance: \"0.01\"\n"))
	if err != nil || profiles["tolerant"].Name != "tolerant" {
		t.Fatalf("profiles=%+v err=%v", profiles, err)
	}
}
