// Package report формирует текстовые отчеты симуляции.
package report

import (
	"cashbackmerge/simulation"
	"fmt"
	"io"
	"maps"
	"math/big"
	"slices"
	"strings"
)

// Write записывает воспроизводимый Markdown-отчет и возвращает ошибки записи.
func Write(w io.Writer, result simulation.Result) error {
	if result.AverageScore == nil || result.ActualMaxRewardRate == nil || result.MaxRewardAllowedRate == nil {
		return fmt.Errorf("incomplete simulation result")
	}
	var text strings.Builder
	fmt.Fprintf(&text, "# Cashback Merge — отчет симуляции\n\nИгроков: %d\n\nЛимит ходов: %d\n\nSeed: %d\n\nСтратегия: %s\n\nПорог максимальной награды: %d%%\n", result.Players, result.MovesLimit, result.Seed, result.Strategy, result.MaxRewardCashback)
	text.WriteString("\n## Правила спавна\n\n| Кэшбэк | Вероятность |\n|---|---:|\n")
	for _, rule := range result.SpawnRules {
		fmt.Fprintf(&text, "| %s%% | %s |\n", rule.Cashback, rule.Probability)
	}
	text.WriteString("\n## Таблица наград\n\n| Кэшбэк | Уровень |\n|---|---:|\n")
	for _, reward := range result.Rewards {
		fmt.Fprintf(&text, "| %s%% | %d |\n", reward.Cashback, reward.Level)
	}
	text.WriteString("\n## Максимальные плитки\n\n| Плитка | Игроков |\n|---|---:|\n")
	for _, tile := range slices.Sorted(maps.Keys(result.MaxTileDistribution)) {
		fmt.Fprintf(&text, "| %d%% | %d |\n", tile, result.MaxTileDistribution[tile])
	}
	text.WriteString("\n## Награды\n\n| Уровень | Игроков |\n|---|---:|\n")
	for _, level := range slices.Sorted(maps.Keys(result.RewardDistribution)) {
		fmt.Fprintf(&text, "| %d | %d |\n", level, result.RewardDistribution[level])
	}
	fmt.Fprintf(&text, "\nСредний score: %s\n\nМаксимальный score: %d\n\nМаксимальную награду получили: %d из %d\n\nФактическая доля: %s (%s%%)\n\nДопустимая доля: %s (%s%%)\n\nСтатус: %s\n",
		result.AverageScore.FloatString(2), result.MaxScore, result.MaxRewardPlayers, result.Players,
		result.ActualMaxRewardRate.RatString(), percent(result.ActualMaxRewardRate),
		result.MaxRewardAllowedRate.RatString(), percent(result.MaxRewardAllowedRate), result.Status)
	n, err := io.WriteString(w, text.String())
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	if n != text.Len() {
		return io.ErrShortWrite
	}
	return nil
}

func percent(value *big.Rat) string {
	return new(big.Rat).Mul(value, big.NewRat(100, 1)).FloatString(2)
}
