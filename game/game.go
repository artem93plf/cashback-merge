// Package game содержит функции для реализации игры
package game

import (
	"cashbackmerge/config"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

// Tile описывает модель плитки на поле
type Tile struct {
	cashback int
}

// Field описывает модель поля игры
type Field [4][4]*Tile

// Line описывает модель строки поля игры
type Line [4]*Tile

type spawnOption struct {
	cashback   int
	upperBound *big.Rat
}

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
	if movesLimit <= 0 {
		return nil, fmt.Errorf("moves limit must be greater than zero")
	}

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

func parseSpawnRules(rules []config.SpawnRule) ([]spawnOption, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("spawn rules must not be empty")
	}

	options := make([]spawnOption, 0, len(rules))
	totalProbability := new(big.Rat)
	for _, rule := range rules {
		probability, err := config.ParseRat(rule.Probability)
		if err != nil {
			return nil, fmt.Errorf("invalid spawn probability: %w", err)
		}
		if probability.Sign() < 0 || probability.Cmp(big.NewRat(1, 1)) > 0 {
			return nil, fmt.Errorf("spawn probability must be between zero and one")
		}

		cashback, err := config.ParseCashback(rule.Cashback)
		if err != nil {
			return nil, fmt.Errorf("invalid spawn cashback: %w", err)
		}

		totalProbability.Add(totalProbability, probability)
		options = append(options, spawnOption{
			cashback:   cashback,
			upperBound: new(big.Rat).Set(totalProbability),
		})
	}

	if totalProbability.Cmp(big.NewRat(1, 1)) != 0 {
		return nil, fmt.Errorf("spawn probabilities must sum to one")
	}

	return options, nil
}

// randomCashback выбирает кэшбэк по подготовленным вероятностным интервалам.
func (g *GameState) randomCashback(options []spawnOption) int {
	const randomBits = 63

	randomValue := new(big.Rat).SetFrac(
		big.NewInt(g.random.Int63()),
		new(big.Int).Lsh(big.NewInt(1), randomBits),
	)

	for _, option := range options {
		if randomValue.Cmp(option.upperBound) < 0 {
			return option.cashback
		}
	}

	return options[len(options)-1].cashback
}

// добавляет 2 начальных плитки на поле
func (g *GameState) addInitialTiles(rules []config.SpawnRule) error {
	options, err := parseSpawnRules(rules)
	if err != nil {
		return err
	}

	firstPos := g.random.Intn(16)

	secondPos := g.random.Intn(16)
	for secondPos == firstPos {
		secondPos = g.random.Intn(16)
	}

	firstCashback := g.randomCashback(options)
	secondCashback := g.randomCashback(options)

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

// mergeLine сдвигает плитки в начало строки и объединяет одинаковые соседние плитки.
func mergeLine(line Line) (Line, int) {
	var compacted Line
	index := 0

	for _, tile := range line {
		if tile != nil {
			compacted[index] = tile
			index++
		}
	}

	var result Line
	resultIndex := 0
	score := 0
	tiles := compacted[:index]

	for len(tiles) > 0 {
		if len(tiles) >= 2 && tiles[0].cashback == tiles[1].cashback {
			mergedCashback := tiles[0].cashback * 2

			result[resultIndex] = &Tile{
				cashback: mergedCashback,
			}

			score += mergedCashback
			tiles = tiles[2:]
		} else {
			result[resultIndex] = tiles[0]
			tiles = tiles[1:]
		}

		resultIndex++
	}

	return result, score
}

// reverseLine возвращает обратную строку
func reverseLine(line Line) Line {
	var result Line

	for i := range len(line) {
		result[i] = line[len(line)-1-i]
	}

	return result
}

// moveLeft производит движение влево
func (g *GameState) moveLeft() (Field, int) {
	var newField Field
	totalScore := 0

	for row := range 4 {
		line := Line(g.field[row])

		mergedLine, score := mergeLine(line)

		newField[row] = mergedLine
		totalScore += score
	}
	return newField, totalScore
}

// moveRight производит движение вправо
func (g *GameState) moveRight() (Field, int) {
	var newField Field
	totalScore := 0

	for row := range 4 {
		line := Line(g.field[row])

		line = reverseLine(line)

		mergedLine, score := mergeLine(line)

		mergedLine = reverseLine(mergedLine)

		newField[row] = mergedLine
		totalScore += score
	}

	return newField, totalScore
}

// moveUp производит движение вверх
func (g *GameState) moveUp() (Field, int) {
	var newField Field
	totalScore := 0

	for col := range 4 {
		var line Line

		for row := range 4 {
			line[row] = g.field[row][col]
		}

		mergedLine, score := mergeLine(line)

		for row := range 4 {
			newField[row][col] = mergedLine[row]
		}

		totalScore += score
	}

	return newField, totalScore
}

// moveDown производит движение вниз
func (g *GameState) moveDown() (Field, int) {
	var newField Field
	totalScore := 0

	for col := range 4 {
		var line Line

		for row := range 4 {
			line[row] = g.field[row][col]
		}

		line = reverseLine(line)

		mergedLine, score := mergeLine(line)

		mergedLine = reverseLine(mergedLine)

		for row := range 4 {
			newField[row][col] = mergedLine[row]
		}

		totalScore += score
	}

	return newField, totalScore
}

// spawnTile добавляет одну новую плитку в переданное поле.
func (g *GameState) spawnTile(field *Field, rules []config.SpawnRule) error {
	options, err := parseSpawnRules(rules)
	if err != nil {
		return err
	}

	var emptyCells [][2]int

	for row := range 4 {
		for col := range 4 {
			if field[row][col] == nil {
				emptyCells = append(emptyCells, [2]int{row, col})
			}
		}
	}

	if len(emptyCells) == 0 {
		return fmt.Errorf("no empty cells")
	}

	position := emptyCells[g.random.Intn(len(emptyCells))]
	cashback := g.randomCashback(options)

	field[position[0]][position[1]] = &Tile{
		cashback: cashback,
	}

	return nil
}

// hasValidMoves проверяет, остался ли хотя бы один возможный ход
func (g *GameState) hasValidMoves() bool {
	moves := []func() (Field, int){
		g.moveUp,
		g.moveDown,
		g.moveLeft,
		g.moveRight,
	}

	for _, move := range moves {
		newField, _ := move()

		if !fieldsEqual(g.field, newField) {
			return true
		}
	}

	return false
}
