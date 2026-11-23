package game

import (
	"cashbackmerge/config"
	"fmt"
)

// Move описывает направление хода
type Move string

// Moves описывает все доступные направления хода
const (
	UP    Move = "UP"
	DOWN  Move = "DOWN"
	LEFT  Move = "LEFT"
	RIGHT Move = "RIGHT"
)

// fieldsEqual проверяет равенство двух полей
func fieldsEqual(first, second Field) bool {
	for row := range 4 {
		for col := range 4 {
			firstTile := first[row][col]
			secondTile := second[row][col]

			if firstTile == nil && secondTile == nil {
				continue
			}

			if firstTile == nil || secondTile == nil {
				return false
			}

			if firstTile.cashback != secondTile.cashback {
				return false
			}
		}
	}

	return true
}

// ApplyMove применяет ход к состоянию
func ApplyMove(
	state *GameState,
	move Move,
	rules []config.SpawnRule,
) error {
	return applyMove(state, move, func(field *Field) error {
		return state.spawnTile(field, rules)
	})
}

// ApplyMove применяет ход с готовыми интервалами кампании.
func (rules *SpawnRules) ApplyMove(state *GameState, move Move) error {
	if rules == nil || len(rules.options) == 0 {
		return fmt.Errorf("prepared spawn rules must not be empty")
	}
	return applyMove(state, move, func(field *Field) error {
		return state.spawnTileWithOptions(field, rules.options)
	})
}

func applyMove(state *GameState, move Move, spawn func(*Field) error) error {
	if state == nil {
		return fmt.Errorf("game state must not be nil")
	}
	if state.finished {
		return nil
	}

	var newField Field
	var moveScore int

	switch move {
	case UP:
		newField, moveScore = state.moveUp()
	case DOWN:
		newField, moveScore = state.moveDown()
	case LEFT:
		newField, moveScore = state.moveLeft()
	case RIGHT:
		newField, moveScore = state.moveRight()
	default:
		return fmt.Errorf("invalid move: %s", move)
	}

	if fieldsEqual(state.field, newField) {
		return nil
	}

	if err := spawn(&newField); err != nil {
		return err
	}

	usedMoves := state.usedMoves + 1
	finished := usedMoves >= state.movesLimit

	if !finished {
		candidate := *state
		candidate.field = newField
		finished = !candidate.hasValidMoves()
	}

	state.field = newField
	state.score += moveScore
	state.usedMoves = usedMoves
	state.finished = finished

	return nil
}
