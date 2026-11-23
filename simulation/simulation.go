// Package simulation запускает воспроизводимые партии и собирает статистику.
package simulation

import (
	"cashbackmerge/config"
	"cashbackmerge/game"
	"cashbackmerge/reward"
	"fmt"
	"math/big"
	"math/rand"
)

// Options задает параметры batch-симуляции.
type Options struct {
	Players  int
	Seed     int64
	Strategy string
}

// Статусы проверки доли максимальных наград.
const (
	StatusOK     = "OK"
	StatusFailed = "FAILED"
)

// Result содержит статистику завершенной симуляции.
// Доли и средний score хранятся точно, округление выполняется только при выводе.
type Result struct {
	Players              int
	MovesLimit           int
	Seed                 int64
	Strategy             string
	SpawnRules           []config.SpawnRule
	Rewards              []config.Reward
	MaxRewardCashback    int
	MaxTileDistribution  map[int]int
	RewardDistribution   map[int]int
	AverageScore         *big.Rat
	MaxScore             int
	MaxRewardPlayers     int
	ActualMaxRewardRate  *big.Rat
	MaxRewardAllowedRate *big.Rat
	Status               string
}

// RewardStatus сравнивает точные доли; равенство лимиту разрешено.
func RewardStatus(actual, allowed *big.Rat) string {
	if actual.Cmp(allowed) > 0 {
		return StatusFailed
	}
	return StatusOK
}

// Run последовательно проводит партии без файлового и консольного ввода-вывода.
func Run(cfg *config.Config, opts Options) (Result, error) {
	if opts.Players <= 0 {
		return Result{}, fmt.Errorf("players must be greater than zero")
	}
	if opts.Strategy != "random" {
		return Result{}, fmt.Errorf("unsupported strategy: %s", opts.Strategy)
	}
	table, err := reward.New(cfg)
	if err != nil {
		return Result{}, err
	}
	maximum := table.MaxRewardCashback()
	maxReward, err := table.Resolve(maximum)
	if err != nil {
		return Result{}, err
	}
	allowed, err := config.ParseRat(cfg.MaxRewardAllowedRate)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		Players: opts.Players, MovesLimit: cfg.MovesLimit, Seed: opts.Seed,
		Strategy: opts.Strategy, MaxRewardCashback: maximum,
		SpawnRules:          append([]config.SpawnRule(nil), cfg.SpawnRules...),
		Rewards:             append([]config.Reward(nil), cfg.Rewards...),
		MaxTileDistribution: make(map[int]int), RewardDistribution: make(map[int]int),
		MaxRewardAllowedRate: allowed,
	}
	rules, err := game.PrepareSpawnRules(cfg.SpawnRules)
	if err != nil {
		return Result{}, err
	}
	totalScore := new(big.Int)
	seeds := rand.New(rand.NewSource(opts.Seed))
	for player := range opts.Players {
		gameSeed, strategySeed := seeds.Int63(), seeds.Int63()
		state, err := play(cfg.MovesLimit, rules, gameSeed, strategySeed)
		if err != nil {
			return Result{}, fmt.Errorf("player %d (seed %d): %w", player+1, gameSeed, err)
		}
		maxTile := state.MaxCashback()
		item, err := table.Resolve(maxTile)
		if err != nil {
			return Result{}, fmt.Errorf("player %d reward: %w", player+1, err)
		}
		result.MaxTileDistribution[maxTile]++
		result.RewardDistribution[item.Level]++
		totalScore.Add(totalScore, big.NewInt(int64(state.Score())))
		result.MaxScore = max(result.MaxScore, state.Score())
		if item.Level == maxReward.Level {
			result.MaxRewardPlayers++
		}
	}
	result.AverageScore = new(big.Rat).SetFrac(totalScore, big.NewInt(int64(opts.Players)))
	result.ActualMaxRewardRate = big.NewRat(int64(result.MaxRewardPlayers), int64(opts.Players))
	result.Status = RewardStatus(result.ActualMaxRewardRate, allowed)
	return result, nil
}

// play выполняет игру с заданным набором параметров и возвращает результаты игры.
func play(movesLimit int, rules *game.SpawnRules, gameSeed, strategySeed int64) (*game.GameState, error) {
	state, err := rules.NewGameState(movesLimit, gameSeed)
	if err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewSource(strategySeed))
	for !state.Finished() {
		moves := state.AvailableMoves()
		if len(moves) == 0 {
			break
		}
		move, err := RandomMove(moves, rng)
		if err != nil {
			return nil, err
		}
		if err := rules.ApplyMove(state, move); err != nil {
			return nil, err
		}
	}
	return state, nil
}
