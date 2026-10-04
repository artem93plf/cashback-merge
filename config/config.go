// Package config содержит функции для загрузки и валидации конфигурации игры
package config

import (
	"fmt"
	"math/big"
	"strconv"
)

// Config описывает конфигурацию игры
type Config struct {
	MovesLimit           int         `json:"movesLimit"`
	SpawnRules           []SpawnRule `json:"spawnRules"`
	MaxRewardCashback    string      `json:"maxRewardCashback"`
	MaxRewardAllowedRate string      `json:"maxRewardAllowedRate"`
	Rewards              []Reward    `json:"rewards"`
}

// SpawnRule описывает правило появления плитки на поле
type SpawnRule struct {
	Cashback    string `json:"cashback"`
	Probability string `json:"probability"`
}

// Reward описывает награду за победу
type Reward struct {
	Cashback string `json:"cashback"`
	Level    int    `json:"level"`
}

// ParseRat парсит строку в формате с десятичными знаками
func ParseRat(s string) (*big.Rat, error) {
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, fmt.Errorf("invalid rational number: %s", s)
	}
	return r, nil
}

// ParseCashback парсит строку в формате целого числа
func ParseCashback(s string) (int, error) {
	cashback, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid cashback: %s", s)
	}
	if cashback <= 0 {
		return 0, fmt.Errorf("cashback must be greater than 0")
	}
	return cashback, nil
}
