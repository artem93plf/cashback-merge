package game

func (g *GameState) MovesLimit() int {
	return g.movesLimit
}

func (g *GameState) UsedMoves() int {
	return g.usedMoves
}

func (g *GameState) Score() int {
	return g.score
}

func (g *GameState) Finished() bool {
	return g.finished
}

func (g *GameState) Field() Field {
	return g.field
}
