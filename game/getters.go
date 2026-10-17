package game

// MovesLimit возвращает лимит использованных ходов
func (g *GameState) MovesLimit() int {
	return g.movesLimit
}

// UsedMoves возвращает количество использованных ходов
func (g *GameState) UsedMoves() int {
	return g.usedMoves
}

// Score возвращает текущий score
func (g *GameState) Score() int {
	return g.score
}

// Finished возвращает признак завершения игры
func (g *GameState) Finished() bool {
	return g.finished
}

// Field возвращает текущее состояние поля
func (g *GameState) Field() Field {
	return g.field
}

// MaxCashback возвращает максимальное значение плитки на поле.
func (g *GameState) MaxCashback() int {
	maximum := 0
	for _, row := range g.field {
		for _, tile := range row {
			if tile != nil && tile.cashback > maximum {
				maximum = tile.cashback
			}
		}
	}
	return maximum
}

// AvailableMoves возвращает допустимые ходы в стабильном порядке.
// Проверка не изменяет состояние игры и генератора случайности.
func (g *GameState) AvailableMoves() []Move {
	if g.finished {
		return nil
	}
	var result []Move
	candidates := []struct {
		direction Move
		preview   func() (Field, int)
	}{
		{UP, g.moveUp}, {DOWN, g.moveDown}, {LEFT, g.moveLeft}, {RIGHT, g.moveRight},
	}
	for _, candidate := range candidates {
		field, _ := candidate.preview()
		if !fieldsEqual(g.field, field) {
			result = append(result, candidate.direction)
		}
	}
	return result
}
