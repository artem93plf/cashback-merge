// Package game содержит функции для реализации игры
package game

import (
	"cashbackmerge/config"
	"fmt"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
)

// Tile описывает модель плитки на поле
type Tile struct {
	cashback int
}

// Field описывает модель поля игры
type Field [4][4]*Tile

// GameState описывает состояние игры
//
//nolint:revive // Имя GameState используется для явного обозначения состояния игры.
type GameState struct {
	field      Field
	movesLimit int
	usedMoves  int
	score      int
	finished   bool
	random     *rand.Rand
}

// NewGameState создает новое состояние игры
func NewGameState(movesLimit int, seed int64, rules []config.SpawnRule) (*GameState, error) {
	gameState := &GameState{
		field:      Field{},
		movesLimit: movesLimit,
		usedMoves:  0,
		score:      0,
		finished:   false,
		random:     rand.New(rand.NewSource(seed)),
	}
	if err := gameState.addInitialTiles(rules); err != nil {
		return nil, err
	}
	return gameState, nil
}

// выютрает кэшбек по вероятности
func (g *GameState) randomCashback(rules []config.SpawnRule) (int, error) {
	n := g.random.Intn(100)

	randomValue := big.NewRat(int64(n), 100)
	currentProbability := new(big.Rat)

	for _, rule := range rules {
		probability := new(big.Rat)
		if _, ok := probability.SetString(rule.Probability); !ok {
			return 0, fmt.Errorf("invalid probability: %s", rule.Probability)
		}

		cashback, err := strconv.Atoi(rule.Cashback)
		if err != nil {
			return 0, fmt.Errorf("invalid cashback: %s", rule.Cashback)
		}

		currentProbability.Add(currentProbability, probability)

		if randomValue.Cmp(currentProbability) < 0 {
			return cashback, nil
		}
	}

	return 0, fmt.Errorf("no spawn rule matched")
}

// добавляет 2 начальных плитки на поле
func (g *GameState) addInitialTiles(rules []config.SpawnRule) error {
	firstPos := g.random.Intn(16)

	secondPos := g.random.Intn(16)
	for secondPos == firstPos {
		secondPos = g.random.Intn(16)
	}

	firstCashback, err := g.randomCashback(rules)
	if err != nil {
		return err
	}

	secondCashback, err := g.randomCashback(rules)
	if err != nil {
		return err
	}

	g.field[firstPos/4][firstPos%4] = &Tile{
		cashback: firstCashback,
	}

	g.field[secondPos/4][secondPos%4] = &Tile{
		cashback: secondCashback,
	}

	return nil
}

// выводит текстовое представление поля
func (g *GameState) String() string {
	var builder strings.Builder

	for i := range 4 {
		for j := range 4 {
			if g.field[i][j] != nil {
				fmt.Fprintf(&builder, "%d ", g.field[i][j].cashback)
			} else {
				builder.WriteString(". ")
			}
		}

		builder.WriteString("\n")
	}

	return builder.String()
}
