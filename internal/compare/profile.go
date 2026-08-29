package compare

import (
	"fmt"
	"math/big"

	"gopkg.in/yaml.v3"

	"github.com/tigusigalpa/pinecanary/internal/decimal"
)

// Profile contains declarative numeric comparison rules. Empty tolerances mean
// exact comparison, which is the safe v0.1 default.
type Profile struct {
	Name              string   `yaml:"-"`
	AbsoluteTolerance string   `yaml:"absolute_tolerance"`
	RelativePercent   string   `yaml:"relative_percent"`
	PriceBasisPoints  string   `yaml:"price_basis_points"`
	IgnoredMetrics    []string `yaml:"ignored_metrics"`
}

type profileFile struct {
	Profiles map[string]Profile `yaml:"profiles"`
}

func LoadProfiles(data []byte) (map[string]Profile, error) {
	var file profileFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if len(file.Profiles) == 0 {
		return nil, fmt.Errorf("comparison profiles are required")
	}
	for name, p := range file.Profiles {
		p.Name = name
		if _, err := p.tolerances(); err != nil {
			return nil, fmt.Errorf("profile %q: %w", name, err)
		}
		file.Profiles[name] = p
	}
	return file.Profiles, nil
}

type tolerances struct{ absolute, relative, priceBPS *big.Rat }

func (p Profile) tolerances() (tolerances, error) {
	var out tolerances
	var err error
	if p.AbsoluteTolerance != "" {
		out.absolute, err = parsePositive(p.AbsoluteTolerance)
		if err != nil {
			return out, fmt.Errorf("absolute_tolerance: %w", err)
		}
	}
	if p.RelativePercent != "" {
		out.relative, err = parsePositive(p.RelativePercent)
		if err != nil {
			return out, fmt.Errorf("relative_percent: %w", err)
		}
	}
	if p.PriceBasisPoints != "" {
		out.priceBPS, err = parsePositive(p.PriceBasisPoints)
		if err != nil {
			return out, fmt.Errorf("price_basis_points: %w", err)
		}
	}
	return out, nil
}
func parsePositive(raw string) (*big.Rat, error) {
	v, err := decimal.Parse(raw)
	if err != nil {
		return nil, err
	}
	if v.Rational.Sign() < 0 {
		return nil, fmt.Errorf("must be non-negative")
	}
	return v.Rational, nil
}
