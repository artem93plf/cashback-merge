// package game_test объявлен для тестирования функций и методов игры
package game_test

import (
	"cashbackmerge/config"
	"cashbackmerge/game"
	"testing"
)

func TestNewGameState(t *testing.T) {
	rules := []config.SpawnRule{
		{
			Cashback:    "1",
			Probability: "0.5",
		},
		{
			Cashback:    "2",
			Probability: "0.5",
		},
	}
	got, err := game.NewGameState(10, 123, rules)
	if err != nil {
		t.Errorf("NewGameState() error = %v", err)
		return
	}
	if got.MovesLimit() != 10 {
		t.Errorf("NewGameState() got = %v, want %v", got.MovesLimit(), 10)
	}
	if got.UsedMoves() != 0 {
		t.Errorf("NewGameState() got = %v, want %v", got.UsedMoves(), 0)
	}
	if got.Score() != 0 {
		t.Errorf("NewGameState() got = %v, want %v", got.Score(), 0)
	}
	if got.Finished() != false {
		t.Errorf("NewGameState() got = %v, want %v", got.Finished(), false)
	}
	field := got.Field()
	c := 0
	for i := range field {
		for j := range field[i] {
			if field[i][j] != nil {
				c++
			}
		}
	}
	if c != 2 {
		t.Errorf("NewGameState() got = %v, want %v", c, 2)
	}
}

func TestGameStateString(t *testing.T) {
	rules := []config.SpawnRule{
		{
			Cashback:    "1",
			Probability: "0.5",
		},
		{
			Cashback:    "2",
			Probability: "0.5",
		},
	}
	got, err := game.NewGameState(10, 123, rules)
	if err != nil {
		t.Errorf("NewGameState() error = %v", err)
		return
	}

	want := ". . . . \n" +
		". . . . \n" +
		". 2 . 1 \n" +
		". . . . \n"

	if got.String() != want {
		t.Errorf("GameState.String() got = %v, want %v", got.String(), want)
	}
}

// func TestGameStateMoveLeft(t *testing.T) {
// 	rules := []config.SpawnRule{
// 		{
// 			Cashback:    "1",
// 			Probability: "0.5",
// 		},
// 		{
// 			Cashback:    "2",
// 			Probability: "0.5",
// 		},
// 	}
// 	got, err := game.NewGameState(10, 123, rules)
// 	if err != nil {
// 		t.Errorf("NewGameState() error = %v", err)
// 		return
// 	}

// 	want := ". . . . \n" +
// 		". . . . \n" +
// 		". 2 . 1 \n" +
// 		". . . . \n"

// 	got.MoveLeft()

// 	if got.String() != want {
// 		t.Errorf("GameState.MoveLeft() got = %v, want %v", got.String(), want)
// 	}
// }

// func TestGameStateMoveRight(t *testing.T) {
// 	rules := []config.SpawnRule{
// 		{
// 			Cashback:    "1",
// 			Probability: "0.5",
// 		},
// 		{
// 			Cashback:    "2",
// 			Probability: "0.5",
// 		},
// 	}
// 	got, err := game.NewGameState(10, 123, rules)
// 	if err != nil {
// 		t.Errorf("NewGameState() error = %v", err)
// 		return
// 	}

// 	want := ". . . . \n" +
// 		". . . . \n" +
// 		". 2 . 1 \n" +
// 		". . . . \n"

// 	got.MoveRight()

// 	if got.String() != want {
// 		t.Errorf("GameState.MoveRight() got = %v, want %v", got.String(), want)
// 	}
// }

// func TestGameStateMoveUp(t *testing.T) {
// 	rules := []config.SpawnRule{
// 		{
// 			Cashback:    "1",
// 			Probability: "0.5",
// 		},
// 		{
// 			Cashback:    "2",
// 			Probability: "0.5",
// 		},
// 	}
// 	got, err := game.NewGameState(10, 123, rules)
// 	if err != nil {
// 		t.Errorf("NewGameState() error = %v", err)
// 		return
// 	}

// 	want := ". . . . \n" +
// 		". . . . \n" +
// 		". 2 . 1 \n" +
// 		". . . . \n"

// 	got.MoveUp()

// 	if got.String() != want {
// 		t.Errorf("GameState.MoveUp() got = %v, want %v", got.String(), want)
// 	}
// }

// func TestGameStateMoveDown(t *testing.T) {
// 	rules := []config.SpawnRule{
// 		{
// 			Cashback:    "1",
// 			Probability: "0.5",
// 		},
// 		{
// 			Cashback:    "2",
// 			Probability: "0.5",
// 		},
// 	}
// 	got, err := game.NewGameState(10, 123, rules)
// 	if err != nil {
// 		t.Errorf("NewGameState() error = %v", err)
// 		return
// 	}

// 	want := ". . . . \n" +
// 		". . . . \n" +
// 		". 2 . 1 \n" +
// 		". . . . \n"

// 	got.MoveDown()

// 	if got.String() != want {
// 		t.Errorf("GameState.MoveDown() got = %v, want %v", got.String(), want)
// 	}
// }
