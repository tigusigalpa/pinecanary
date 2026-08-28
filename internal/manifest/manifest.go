package manifest

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

const Schema = "pinecanary.manifest.v1"

type Manifest struct {
	Schema            string            `json:"schema"`
	Project           string            `json:"project"`
	Variant           string            `json:"variant"`
	StrategyVersion   string            `json:"strategy_version"`
	ScriptRevision    string            `json:"script_revision"`
	Inputs            map[string]string `json:"inputs"`
	ComparisonProfile string            `json:"comparison_profile"`
}

func Decode(data []byte) (Manifest, error) {
	var m Manifest
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return m, fmt.Errorf("invalid manifest: %w", err)
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return m, fmt.Errorf("invalid manifest: trailing JSON")
	}
	if m.Schema != Schema || m.Project == "" || m.Variant == "" || m.StrategyVersion == "" || m.ScriptRevision == "" || len(m.Inputs) == 0 {
		return m, fmt.Errorf("invalid manifest fields")
	}
	for k, v := range m.Inputs {
		if k == "" || v == "" {
			return m, fmt.Errorf("invalid manifest input")
		}
	}
	return m, nil
}

// ConfigJSON makes map order irrelevant and is suitable for durable provenance.
func ConfigJSON(inputs map[string]string) ([]byte, error) {
	keys := make([]string, 0, len(inputs))
	for k := range inputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(inputs[k])
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return []byte(b.String()), nil
}

func ConfigHash(inputs map[string]string) (string, error) {
	b, err := ConfigJSON(inputs)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:]), nil
}
