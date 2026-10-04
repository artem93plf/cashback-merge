package config

import (
	"fmt"
	"math/big"
	"strconv"
)

// Validate валидирует конфигурацию игры
func Validate(config *Config) error {
	if len(config.SpawnRules) == 0 {
		return fmt.Errorf("SpawnRules is empty")
	}
	if config.MovesLimit <= 0 {
		return fmt.Errorf("MovesLimit must be greater than 0")
	}
	sum := new(big.Rat)
	for _, rule := range config.SpawnRules {
		probability, err := ParseRat(rule.Probability)
		if err != nil {
			return fmt.Errorf("invalid probability: %w", err)
		}
		if probability.Sign() < 0 {
			return fmt.Errorf("probability must be greater than 0")
		}

		sum.Add(sum, probability)
	}

	if sum.Cmp(big.NewRat(1, 1)) != 0 {
		return fmt.Errorf("probabilities must sum up to 1")
	}
	for _, rule := range config.SpawnRules {
		_, err := ParseCashback(rule.Cashback)
		if err != nil {
			return fmt.Errorf("invalid cashback: %w", err)
		}
	}
	err := validateRewards(config)
	if err != nil {
		return err
	}

	return nil
}

// validateRewards валидирует награды
func validateRewards(config *Config) error {
	rewards := make(map[int]bool)
	for _, reward := range config.Rewards {
		cashback, err := strconv.Atoi(reward.Cashback)
		if err != nil {
			return fmt.Errorf("invalid cashback: %w", err)
		}
		if cashback <= 0 {
			return fmt.Errorf("cashback must be greater than 0")
		}
		if rewards[cashback] {
			return fmt.Errorf("cashback %d is already used", cashback)
		}
		rewards[cashback] = true
	}
	maxCashback, err := strconv.Atoi(config.MaxRewardCashback)
	if err != nil {
		return fmt.Errorf("invalid maxCashback: %w", err)
	}
	for cashback := 1; cashback <= maxCashback; cashback *= 2 {
		if !rewards[cashback] {
			return fmt.Errorf("cashback %d is not used", cashback)
		}
	}
	return nil
}
