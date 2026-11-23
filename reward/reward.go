// Package reward определяет награду по максимальной плитке игрока.
package reward

import (
	"cashbackmerge/config"
	"fmt"
)

// Table хранит подготовленную таблицу наград кампании.
type Table struct {
	maximum int
	levels  map[int]config.Reward
}

// New проверяет конфигурацию и подготавливает таблицу для всех партий.
func New(cfg *config.Config) (*Table, error) {
	if err := config.Validate(cfg); err != nil {
		return nil, err
	}
	maximum, err := config.ParseCashback(cfg.MaxRewardCashback)
	if err != nil {
		return nil, err
	}
	table := &Table{maximum: maximum, levels: make(map[int]config.Reward)}
	for _, item := range cfg.Rewards {
		cashback, err := config.ParseCashback(item.Cashback)
		if err != nil {
			return nil, err
		}
		table.levels[cashback] = item
	}
	return table, nil
}

// MaxRewardCashback возвращает подготовленный порог максимальной награды.
func (t *Table) MaxRewardCashback() int {
	return t.maximum
}

// Resolve возвращает награду; плитки выше порога получают максимальную награду.
func (t *Table) Resolve(maxCashback int) (config.Reward, error) {
	if maxCashback <= 0 {
		return config.Reward{}, fmt.Errorf("maximum tile must be positive")
	}
	cashback := min(maxCashback, t.maximum)
	item, ok := t.levels[cashback]
	if !ok {
		return config.Reward{}, fmt.Errorf("no reward for cashback %d", cashback)
	}
	return item, nil
}
