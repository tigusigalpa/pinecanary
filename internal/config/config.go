package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Listen                                 string        `yaml:"listen"`
		PublicBaseURL                          string        `yaml:"public_base_url"`
		MaxBodyBytes                           int64         `yaml:"max_body_bytes"`
		ReadTimeout, WriteTimeout, IdleTimeout time.Duration `yaml:"-"`
	} `yaml:"server"`
	Storage struct {
		SQLitePath  string        `yaml:"sqlite_path"`
		BusyTimeout time.Duration `yaml:"-"`
	} `yaml:"storage"`
	Contract struct {
		TargetEmitterChars int `yaml:"target_emitter_chars"`
		MaxConfigFields    int `yaml:"max_config_fields"`
		MaxMetrics         int `yaml:"max_metrics"`
		MaxKeyChars        int `yaml:"max_key_chars"`
		MaxValueChars      int `yaml:"max_value_chars"`
	} `yaml:"contract"`
	Comparison struct {
		Workers          int    `yaml:"workers"`
		ScanIntervalText string `yaml:"scan_interval"`
		DefaultGraceText string `yaml:"default_grace"`
		DecisionProfile  string `yaml:"decision_profile"`
		ProfileFile      string `yaml:"profile_file"`
		NumericProfile   string `yaml:"numeric_profile"`
	} `yaml:"comparison"`
}

func Default() Config {
	var c Config
	c.Server.Listen = "127.0.0.1:8080"
	c.Server.MaxBodyBytes = 65536
	c.Storage.SQLitePath = "./data/pinecanary.db"
	c.Contract.TargetEmitterChars = 8192
	c.Contract.MaxConfigFields = 32
	c.Contract.MaxMetrics = 32
	c.Contract.MaxKeyChars = 64
	c.Contract.MaxValueChars = 128
	c.Comparison.Workers = 1
	c.Comparison.ScanIntervalText = "1s"
	c.Comparison.DefaultGraceText = "30s"
	c.Comparison.DecisionProfile = "canonical-v1"
	c.Comparison.NumericProfile = "exact"
	return c
}
func Load(path string) (Config, error) {
	c := Default()
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = yaml.Unmarshal(b, &c); e != nil {
		return c, e
	}
	if e = Validate(c); e != nil {
		return c, e
	}
	return c, nil
}
func Validate(c Config) error {
	if c.Server.Listen == "" || c.Storage.SQLitePath == "" {
		return fmt.Errorf("server.listen and storage.sqlite_path are required")
	}
	if c.Server.MaxBodyBytes < 1024 || c.Server.MaxBodyBytes > 65536 {
		return fmt.Errorf("server.max_body_bytes must be between 1024 and 65536")
	}
	if c.Contract.MaxConfigFields < 1 || c.Contract.MaxMetrics < 1 || c.Contract.MaxKeyChars < 1 || c.Contract.MaxValueChars < 1 {
		return fmt.Errorf("contract limits must be positive")
	}
	if c.Comparison.Workers < 1 {
		return fmt.Errorf("comparison.workers must be positive")
	}
	if _, err := time.ParseDuration(c.Comparison.ScanIntervalText); err != nil {
		return fmt.Errorf("comparison.scan_interval: %w", err)
	}
	if _, err := time.ParseDuration(c.Comparison.DefaultGraceText); err != nil {
		return fmt.Errorf("comparison.default_grace: %w", err)
	}
	return nil
}
func (c Config) ScanInterval() time.Duration {
	d, _ := time.ParseDuration(c.Comparison.ScanIntervalText)
	return d
}
func (c Config) DefaultGrace() time.Duration {
	d, _ := time.ParseDuration(c.Comparison.DefaultGraceText)
	return d
}
