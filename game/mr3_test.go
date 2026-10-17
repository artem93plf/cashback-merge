package game

import (
	"cashbackmerge/config"
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func TestWeightedIntervals(t *testing.T) {
	options, err := parseSpawnRules([]config.SpawnRule{
		{Cashback: "8", Probability: "0"},
		{Cashback: "1", Probability: "0.85"},
		{Cashback: "16", Probability: "0"},
		{Cashback: "2", Probability: "0.15"},
		{Cashback: "32", Probability: "0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 20 {
		want := 1
		if i >= 17 {
			want = 2
		}
		if got := cashbackAt(options, big.NewInt(int64(i))); got != want {
			t.Fatalf("sample=%d: got %d want %d", i, got, want)
		}
	}
	options, err = parseSpawnRules([]config.SpawnRule{{Cashback: "1", Probability: "0"}, {Cashback: "4", Probability: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	state := &GameState{random: rand.New(rand.NewSource(42))}
	for range 20 {
		if got := state.randomCashback(options); got != 4 {
			t.Fatalf("got %d", got)
		}
	}
}

func TestAvailableMovesAndMaximum(t *testing.T) {
	state := &GameState{field: testField([4][4]int{{16, 0, 0, 0}})}
	if got := state.MaxCashback(); got != 16 {
		t.Fatalf("maximum = %d", got)
	}
	if got := state.AvailableMoves(); !reflect.DeepEqual(got, []Move{DOWN, RIGHT}) {
		t.Fatalf("moves = %v", got)
	}
	state.finished = true
	if len(state.AvailableMoves()) != 0 {
		t.Fatal("finished state has moves")
	}
	if got := (&GameState{}).MaxCashback(); got != 0 {
		t.Fatalf("empty maximum = %d", got)
	}
	state = &GameState{field: testField([4][4]int{{1, 2, 1, 2}, {2, 1, 2, 1}, {1, 2, 1, 2}, {2, 1, 2, 1}})}
	if len(state.AvailableMoves()) != 0 {
		t.Fatal("blocked state has moves")
	}
}

func TestPreviewPreservesRandomness(t *testing.T) {
	rules := []config.SpawnRule{{Cashback: "1", Probability: "0.85"}, {Cashback: "2", Probability: "0.15"}}
	first, err := NewGameState(20, 42, rules)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewGameState(20, 42, rules)
	if err != nil {
		t.Fatal(err)
	}
	before := first.String()
	for range 5 {
		first.AvailableMoves()
	}
	if before != first.String() || first.Score() != 0 || first.UsedMoves() != 0 {
		t.Fatal("preview changed state")
	}
	move := first.AvailableMoves()[0]
	for _, state := range []*GameState{first, second} {
		if err := ApplyMove(state, move, rules); err != nil {
			t.Fatal(err)
		}
	}
	if first.String() != second.String() || first.Score() != second.Score() {
		t.Fatal("preview consumed randomness")
	}
}
