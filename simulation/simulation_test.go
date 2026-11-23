package simulation_test

import (
	"cashbackmerge/config"
	"cashbackmerge/game"
	"cashbackmerge/simulation"
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func TestRun(t *testing.T) {
	cfg := &config.Config{MovesLimit: 1, SpawnRules: []config.SpawnRule{{Cashback: "1", Probability: "0.5"}, {Cashback: "1", Probability: "0.5"}}, MaxRewardCashback: "8", MaxRewardAllowedRate: "0", Rewards: []config.Reward{{Cashback: "1", Level: 1}, {Cashback: "2", Level: 2}, {Cashback: "4", Level: 3}, {Cashback: "8", Level: 4}}}
	opts := simulation.Options{Players: 100, Seed: 42, Strategy: "random"}
	first, err := simulation.Run(cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	second, err := simulation.Run(cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("results are not reproducible")
	}
	if first.Status != "OK" || first.MaxRewardPlayers != 0 {
		t.Fatalf("unexpected result: %+v", first)
	}
	tiles, rewards := 0, 0
	for _, count := range first.MaxTileDistribution {
		tiles += count
	}
	for _, count := range first.RewardDistribution {
		rewards += count
	}
	if tiles != opts.Players || rewards != opts.Players {
		t.Fatal("distribution counts do not match players")
	}
	// При одном ходе двух единиц score равен 2 только у игроков с плиткой 2.
	wantAverage := big.NewRat(int64(2*first.MaxTileDistribution[2]), int64(opts.Players))
	if first.AverageScore.Cmp(wantAverage) != 0 {
		t.Fatalf("average = %s want %s", first.AverageScore, wantAverage)
	}
	wantMax := 0
	if first.MaxTileDistribution[2] > 0 {
		wantMax = 2
	}
	if first.MaxScore != wantMax {
		t.Fatalf("max score=%d", first.MaxScore)
	}
	cfg.MaxRewardCashback = "1"
	cfg.Rewards = cfg.Rewards[:1]
	failed, err := simulation.Run(cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != "FAILED" || failed.MaxRewardPlayers != opts.Players || failed.ActualMaxRewardRate.Cmp(big.NewRat(1, 1)) != 0 {
		t.Fatalf("unexpected failed result: %+v", failed)
	}
	opts.Players = 1
	if _, err := simulation.Run(cfg, opts); err != nil {
		t.Fatal(err)
	}
	for _, players := range []int{0, -1} {
		opts.Players = players
		if _, err := simulation.Run(cfg, opts); err == nil {
			t.Fatal("invalid players accepted")
		}
	}
	opts.Players, opts.Strategy = 1, "unknown"
	if _, err := simulation.Run(cfg, opts); err == nil {
		t.Fatal("unknown strategy accepted")
	}
	if _, err := simulation.Run(nil, opts); err == nil {
		t.Fatal("nil config accepted")
	}
}

func TestRewardStatus(t *testing.T) {
	for _, tt := range []struct{ actual, allowed, want string }{
		{"19/100", "0.2", "OK"},
		{"1/5", "0.2", "OK"},
		{"21/100", "0.2", "FAILED"},
		{"1/3", "0.3333333333", "FAILED"},
		{"0", "0", "OK"},
		{"1", "1", "OK"},
	} {
		actual, _ := new(big.Rat).SetString(tt.actual)
		allowed, _ := new(big.Rat).SetString(tt.allowed)
		if got := simulation.RewardStatus(actual, allowed); got != tt.want {
			t.Fatalf("%s vs %s: %s", tt.actual, tt.allowed, got)
		}
	}
}

func TestRandomMove(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	move, err := simulation.RandomMove([]game.Move{game.LEFT}, rng)
	if err != nil || move != game.LEFT {
		t.Fatalf("move=%s err=%v", move, err)
	}
	if _, err := simulation.RandomMove(nil, rng); err == nil {
		t.Fatal("empty moves accepted")
	}
	if _, err := simulation.RandomMove([]game.Move{game.UP}, nil); err == nil {
		t.Fatal("nil RNG accepted")
	}
	moves := []game.Move{game.UP, game.RIGHT}
	other := rand.New(rand.NewSource(9))
	expected := rand.New(rand.NewSource(9))
	for range 20 {
		got, err := simulation.RandomMove(moves, other)
		if err != nil || got != moves[expected.Intn(len(moves))] {
			t.Fatal("unexpected random choice")
		}
	}
}
