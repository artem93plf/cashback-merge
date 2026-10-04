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
