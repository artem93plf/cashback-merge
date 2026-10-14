package game

import (
	"math/big"
	"math/rand"
	"reflect"
	"testing"

	"cashbackmerge/config"
)

func testLine(values [4]int) Line {
	var line Line
	for i, value := range values {
		if value != 0 {
			line[i] = &Tile{cashback: value}
		}
	}
	return line
}

func testField(values [4][4]int) Field {
	var field Field
	for i, row := range values {
		field[i] = testLine(row)
	}
	return field
}

func TestMergeLine(t *testing.T) {
	tests := []struct {
		name        string
		input, want [4]int
		score       int
	}{
		{"empty", [4]int{}, [4]int{}, 0},
		{"compact", [4]int{0, 1, 0, 2}, [4]int{1, 2}, 0},
		{"different", [4]int{1, 2, 4, 8}, [4]int{1, 2, 4, 8}, 0},
		{"merge across gaps", [4]int{1, 0, 0, 1}, [4]int{2}, 2},
		{"no repeated merge", [4]int{1, 1, 2}, [4]int{2, 2}, 2},
		{"three equal", [4]int{2, 2, 2}, [4]int{4, 2}, 4},
		{"four equal", [4]int{2, 2, 2, 2}, [4]int{4, 4}, 8},
		{"two pairs", [4]int{2, 2, 4, 4}, [4]int{4, 8}, 12},
		{"trailing pair", [4]int{1, 2, 2, 4}, [4]int{1, 4, 4}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := testLine(tt.input)
			got, score := mergeLine(input)
			if !reflect.DeepEqual(got, testLine(tt.want)) || score != tt.score {
				t.Fatalf("mergeLine(%v) = %v, score %d; want %v, score %d", tt.input, got, score, tt.want, tt.score)
			}
			if !reflect.DeepEqual(input, testLine(tt.input)) {
				t.Fatal("input tiles mutated")
			}
		})
	}
}

func TestReverseLine(t *testing.T) {
	input := testLine([4]int{1, 0, 2, 4})
	want := Line{input[3], input[2], input[1], input[0]}
	if got := reverseLine(input); got != want {
		t.Fatalf("reverseLine() = %v, want %v", got, want)
	}
	if got := reverseLine(reverseLine(input)); got != input {
		t.Fatal("double reversal changed line")
	}
}

func TestDirectionalMoves(t *testing.T) {
	initial := [4][4]int{{1, 0, 1, 2}, {1, 2, 0, 2}, {4, 2, 4, 0}, {4, 0, 4, 2}}
	tests := []struct {
		name  string
		move  func(*GameState) (Field, int)
		want  [4][4]int
		score int
	}{
		{"left", (*GameState).moveLeft, [4][4]int{{2, 2}, {1, 4}, {4, 2, 4}, {8, 2}}, 14},
		{"right", (*GameState).moveRight, [4][4]int{{0, 0, 2, 2}, {0, 0, 1, 4}, {0, 4, 2, 4}, {0, 0, 8, 2}}, 14},
		{"up", (*GameState).moveUp, [4][4]int{{2, 4, 1, 4}, {8, 0, 8, 2}}, 26},
		{"down", (*GameState).moveDown, [4][4]int{{}, {}, {2, 0, 1, 2}, {8, 4, 8, 4}}, 26},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := &GameState{field: testField(initial), score: 7, usedMoves: 2}
			got, score := tt.move(state)
			if !reflect.DeepEqual(got, testField(tt.want)) || score != tt.score {
				t.Fatalf("unexpected field or score: field=%v score=%d, want score=%d", got, score, tt.score)
			}
			if !reflect.DeepEqual(state.field, testField(initial)) || state.score != 7 || state.usedMoves != 2 {
				t.Fatal("preview move mutated state")
			}
		})
	}
}

func TestFieldsEqual(t *testing.T) {
	tests := []struct {
		name          string
		first, second [4][4]int
		want          bool
	}{
		{"empty", [4][4]int{}, [4][4]int{}, true},
		{"equal values distinct pointers", [4][4]int{{1}}, [4][4]int{{1}}, true},
		{"first empty", [4][4]int{}, [4][4]int{{1}}, false},
		{"second empty", [4][4]int{{1}}, [4][4]int{}, false},
		{"different values", [4][4]int{{1}}, [4][4]int{{2}}, false},
		{"last cell", [4][4]int{}, [4][4]int{{}, {}, {}, {0, 0, 0, 1}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fieldsEqual(testField(tt.first), testField(tt.second)); got != tt.want {
				t.Fatalf("fieldsEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseSpawnRules(t *testing.T) {
	tests := []struct {
		name  string
		rules []config.SpawnRule
	}{
		{"empty", nil},
		{"invalid probability", []config.SpawnRule{{Cashback: "1", Probability: "bad"}}},
		{"negative probability", []config.SpawnRule{{Cashback: "1", Probability: "-0.1"}}},
		{"probability above one", []config.SpawnRule{{Cashback: "1", Probability: "1.1"}}},
		{"invalid cashback", []config.SpawnRule{{Cashback: "bad", Probability: "1"}}},
		{"zero cashback", []config.SpawnRule{{Cashback: "0", Probability: "1"}}},
		{"sum below one", []config.SpawnRule{{Cashback: "1", Probability: "0.9"}}},
		{"sum above one", []config.SpawnRule{{Cashback: "1", Probability: "0.6"}, {Cashback: "2", Probability: "0.6"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSpawnRules(tt.rules); err == nil {
				t.Fatal("expected invalid rules error")
			}
		})
	}
	options, err := parseSpawnRules([]config.SpawnRule{{Cashback: "1", Probability: "0"}, {Cashback: "2", Probability: "0.1"}, {Cashback: "4", Probability: "0.9"}})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		cashback int
		bound    *big.Rat
	}{{1, big.NewRat(0, 1)}, {2, big.NewRat(1, 10)}, {4, big.NewRat(1, 1)}} {
		if options[i].cashback != want.cashback || options[i].upperBound.Cmp(want.bound) != 0 {
			t.Fatalf("incorrect interval %d: %+v", i, options[i])
		}
	}
}

func TestSpawnTile(t *testing.T) {
	rules := []config.SpawnRule{{Cashback: "8", Probability: "1"}}
	for _, name := range []string{"one empty cell", "full field", "invalid rules"} {
		t.Run(name, func(t *testing.T) {
			values := [4][4]int{{1, 2, 1, 2}, {2, 1, 2, 1}, {1, 2, 1, 2}, {2, 1, 2, 1}}
			if name != "full field" {
				values[3][3] = 0
			}
			field := testField(values)
			state := &GameState{random: rand.New(rand.NewSource(1))}
			inputRules := rules
			if name == "invalid rules" {
				inputRules = nil
			}
			err := state.spawnTile(&field, inputRules)
			if name == "one empty cell" {
				if err != nil {
					t.Fatal(err)
				}
				values[3][3] = 8
			} else if err == nil {
				t.Fatal("expected spawn error")
			}
			if !reflect.DeepEqual(field, testField(values)) {
				t.Fatal("unexpected field after spawn")
			}
		})
	}
}

func TestApplyMoveWhiteBox(t *testing.T) {
	rules := []config.SpawnRule{{Cashback: "1", Probability: "1"}}
	if err := ApplyMove(nil, LEFT, rules); err == nil {
		t.Fatal("nil state accepted")
	}
	for _, direction := range []Move{LEFT, RIGHT, UP, DOWN} {
		t.Run(string(direction), func(t *testing.T) {
			state := &GameState{field: testField([4][4]int{{}, {0, 2, 2}, {0, 2}}), movesLimit: 10, score: 5, usedMoves: 2, random: rand.New(rand.NewSource(1))}
			if err := ApplyMove(state, direction, rules); err != nil {
				t.Fatal(err)
			}
			count, sum, spawned := 0, 0, 0
			for _, row := range state.field {
				for _, tile := range row {
					if tile != nil {
						count++
						sum += tile.cashback
						if tile.cashback == 1 {
							spawned++
						}
					}
				}
			}
			if count != 3 || sum != 7 || spawned != 1 || state.Score() != 9 || state.UsedMoves() != 3 || state.Finished() {
				t.Fatalf("unexpected state: %+v, tiles=%d sum=%d spawned=%d", state, count, sum, spawned)
			}
		})
	}
	for _, name := range []string{"unchanged", "finished", "invalid direction", "invalid rules"} {
		t.Run(name, func(t *testing.T) {
			state := &GameState{field: testField([4][4]int{{1}}), movesLimit: 10, usedMoves: 2, score: 8, random: rand.New(rand.NewSource(1))}
			direction, inputRules := LEFT, rules
			switch name {
			case "finished":
				state.finished = true
				direction = RIGHT
			case "invalid direction":
				direction = Move("bad")
			case "invalid rules":
				direction = RIGHT
				inputRules = nil
			}
			before := *state
			originalField := testField([4][4]int{{1}})
			err := ApplyMove(state, direction, inputRules)
			wantErr := name == "invalid direction" || name == "invalid rules"
			if (err != nil) != wantErr {
				t.Fatalf("error = %v, wantErr %v", err, wantErr)
			}
			if *state != before || !reflect.DeepEqual(state.field, originalField) {
				t.Fatal("state changed on ignored or rejected move")
			}
		})
	}
}

func TestGameFinishes(t *testing.T) {
	for _, name := range []string{"move limit", "no valid moves", "32 is not terminal"} {
		t.Run(name, func(t *testing.T) {
			state := &GameState{field: testField([4][4]int{{16, 16}}), movesLimit: 10, random: rand.New(rand.NewSource(1))}
			rules := []config.SpawnRule{{Cashback: "1", Probability: "1"}}
			if name == "move limit" {
				state.movesLimit = 1
			}
			if name == "no valid moves" {
				state.field = testField([4][4]int{{1, 1, 8, 16}, {4, 16, 32, 64}, {8, 32, 64, 128}, {16, 64, 128, 256}})
				rules = []config.SpawnRule{{Cashback: "1", Probability: "1"}}
			}
			if err := ApplyMove(state, LEFT, rules); err != nil {
				t.Fatal(err)
			}
			if want := name != "32 is not terminal"; state.Finished() != want {
				t.Fatalf("Finished() = %v, want %v", state.Finished(), want)
			}
			if name == "no valid moves" && state.hasValidMoves() {
				t.Fatal("blocked field has valid moves")
			}
		})
	}
}

func TestGameStateStringWhiteBox(t *testing.T) {
	state := &GameState{field: testField([4][4]int{{1, 0, 32}, {}, {}, {0, 2}})}
	want := "1 . 32 . \n. . . . \n. . . . \n. 2 . . \n"
	if got := state.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
