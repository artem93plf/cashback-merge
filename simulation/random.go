package simulation

import (
	"cashbackmerge/game"
	"fmt"
	"math/rand"
)

// RandomMove равновероятно выбирает направление из списка допустимых ходов.
func RandomMove(moves []game.Move, rng *rand.Rand) (game.Move, error) {
	if len(moves) == 0 {
		return "", fmt.Errorf("no available moves")
	}
	if rng == nil {
		return "", fmt.Errorf("random source must not be nil")
	}
	return moves[rng.Intn(len(moves))], nil
}
