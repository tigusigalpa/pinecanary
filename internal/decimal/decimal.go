// Package decimal implements the deliberately small, strict decimal contract
// used by PineCanary. It accepts ordinary base-10 decimal notation only.
package decimal

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

var grammar = regexp.MustCompile(`^-?(?:0|[0-9]+)(?:\.[0-9]+)?$`)

// Value retains source formatting while making exact numeric equality explicit.
type Value struct {
	Raw       string
	Canonical string
	Rational  *big.Rat
}

// Parse rejects whitespace, exponent notation, NaN and every non-decimal form.
func Parse(raw string) (Value, error) {
	if raw == "" || strings.TrimSpace(raw) != raw || !grammar.MatchString(raw) {
		return Value{}, fmt.Errorf("invalid decimal")
	}
	r, ok := new(big.Rat).SetString(raw)
	if !ok {
		return Value{}, fmt.Errorf("invalid decimal")
	}
	return Value{Raw: raw, Canonical: canonical(raw, r), Rational: r}, nil
}

func canonical(raw string, r *big.Rat) string {
	if r.Sign() == 0 {
		return "0"
	}
	negative := strings.HasPrefix(raw, "-")
	s := strings.TrimPrefix(raw, "-")
	parts := strings.SplitN(s, ".", 2)
	integer := strings.TrimLeft(parts[0], "0")
	if integer == "" {
		integer = "0"
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = strings.TrimRight(parts[1], "0")
	}
	result := integer
	if fraction != "" {
		result += "." + fraction
	}
	if negative {
		result = "-" + result
	}
	return result
}
