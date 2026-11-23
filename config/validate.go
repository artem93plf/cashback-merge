package config

import (
	"fmt"
	"math/big"
)

// Validate валидирует конфигурацию игры
func Validate(config *Config) error {
	if config == nil {
		return fmt.Errorf("config must not be nil")
	}
	if len(config.SpawnRules) == 0 {
		return fmt.Errorf("SpawnRules is empty")
	}
	if config.MovesLimit <= 0 {
		return fmt.Errorf("MovesLimit must be greater than 0")
	}
	if rate, err := ParseRat(config.MaxRewardAllowedRate); err != nil {
		return fmt.Errorf("invalid MaxRewardAllowedRate: %w", err)
	} else if rate.Cmp(big.NewRat(1, 1)) > 0 || rate.Sign() < 0 {
		return fmt.Errorf("MaxRewardAllowedRate must be between 0 and 1")
	}

	sum := new(big.Rat)
	for _, rule := range config.SpawnRules {
		probability, err := ParseRat(rule.Probability)
		if err != nil {
			return fmt.Errorf("invalid probability: %w", err)
		}
		if probability.Sign() <= 0 || probability.Cmp(big.NewRat(1, 1)) >= 0 {
			return fmt.Errorf("probability must be greater than 0 and less than 1")
		}

		sum.Add(sum, probability)
	}

	if sum.Cmp(big.NewRat(1, 1)) != 0 {
		return fmt.Errorf("probabilities must sum up to 1")
	}
	for _, rule := range config.SpawnRules {
		_, err := parseTileCashback(rule.Cashback)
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

// parseTileCashback проверяет значения плиток кампании.
func parseTileCashback(value string) (int, error) {
	cashback, err := ParseCashback(value)
	if err != nil {
		return 0, err
	}
	if cashback&(cashback-1) != 0 {
		return 0, fmt.Errorf("cashback must be a power of two")
	}
	return cashback, nil
}

// validateRewards проверяет полную таблицу до максимальной награды.
func validateRewards(cfg *Config) error {
	maxCashback, err := parseTileCashback(cfg.MaxRewardCashback)
	if err != nil {
		return fmt.Errorf("invalid maxRewardCashback: %w", err)
	}
	rewards := make(map[int]bool)
	for _, reward := range cfg.Rewards {
		cashback, err := parseTileCashback(reward.Cashback)
		if err != nil {
			return fmt.Errorf("invalid reward cashback: %w", err)
		}
		if cashback > maxCashback {
			return fmt.Errorf("reward cashback exceeds maxRewardCashback")
		}
		if reward.Level <= 0 {
			return fmt.Errorf("reward level must be greater than zero")
		}
		if rewards[cashback] {
			return fmt.Errorf("cashback %d is already used", cashback)
		}
		rewards[cashback] = true
	}
	for cashback := 1; ; cashback *= 2 {
		if !rewards[cashback] {
			return fmt.Errorf("cashback %d is not used", cashback)
		}
		if cashback == maxCashback {
			break
		}
	}
	return nil
}
