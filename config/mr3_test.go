package config_test

import (
	"cashbackmerge/config"
	"testing"
)

func TestRewardValidation(t *testing.T) {
	for _, value := range []string{"", "bad", "-0.1", "1.01", "0", "1", "0.20"} {
		t.Run("rate="+value, func(t *testing.T) {
			cfg, err := config.Load("../testdata/config.json")
			if err != nil {
				t.Fatal(err)
			}
			cfg.MaxRewardAllowedRate = value
			valid := value == "0" || value == "1" || value == "0.20"
			if err := config.Validate(cfg); (err == nil) != valid {
				t.Fatalf("Validate() = %v, valid=%v", err, valid)
			}
		})
	}
	if err := config.Validate(nil); err == nil {
		t.Fatal("nil config accepted")
	}
	cases := map[string]func(*config.Config){
		"zero maximum":      func(c *config.Config) { c.MaxRewardCashback = "0" },
		"negative maximum":  func(c *config.Config) { c.MaxRewardCashback = "-2" },
		"invalid maximum":   func(c *config.Config) { c.MaxRewardCashback = "bad" },
		"non power maximum": func(c *config.Config) { c.MaxRewardCashback = "3" },
		"non power spawn":   func(c *config.Config) { c.SpawnRules[0].Cashback = "3" },
		"missing reward":    func(c *config.Config) { c.Rewards = c.Rewards[:1] },
		"empty rewards":     func(c *config.Config) { c.Rewards = nil },
		"duplicate reward":  func(c *config.Config) { c.Rewards = append(c.Rewards, c.Rewards[0]) },
		"zero level":        func(c *config.Config) { c.Rewards[0].Level = 0 },
		"excess reward":     func(c *config.Config) { c.Rewards = append(c.Rewards, config.Reward{Cashback: "4", Level: 3}) },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.Load("../testdata/config.json")
			if err != nil {
				t.Fatal(err)
			}
			change(cfg)
			if err := config.Validate(cfg); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}
