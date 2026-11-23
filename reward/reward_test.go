package reward_test

import (
	"cashbackmerge/config"
	"cashbackmerge/reward"
	"strconv"
	"testing"
)

func TestResolve(t *testing.T) {
	cfg := &config.Config{MovesLimit: 1, SpawnRules: []config.SpawnRule{{Cashback: "1", Probability: "0.5"}, {Cashback: "1", Probability: "0.5"}}, MaxRewardCashback: "32", MaxRewardAllowedRate: "0.2"}
	for value, level := 1, 1; value <= 32; value, level = value*2, level+1 {
		cfg.Rewards = append(cfg.Rewards, config.Reward{Cashback: strconv.Itoa(value), Level: level})
	}
	table, err := reward.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ tile, level int }{{1, 1}, {16, 5}, {32, 6}, {64, 6}, {128, 6}} {
		got, err := table.Resolve(tt.tile)
		if err != nil || got.Level != tt.level {
			t.Fatalf("tile=%d: got=%v err=%v", tt.tile, got, err)
		}
	}
	for _, tile := range []int{0, -1, 3} {
		if _, err := table.Resolve(tile); err == nil {
			t.Fatalf("accepted tile %d", tile)
		}
	}
	if _, err := reward.New(nil); err == nil {
		t.Fatal("nil config accepted")
	}
}
