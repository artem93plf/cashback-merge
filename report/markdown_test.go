package report_test

import (
	"bytes"
	"cashbackmerge/report"
	"cashbackmerge/simulation"
	"errors"
	"io"
	"math/big"
	"strings"
	"testing"
)

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestWrite(t *testing.T) {
	result := simulation.Result{
		Players: 10, MovesLimit: 100, Seed: 42, Strategy: "random", MaxRewardCashback: 32,
		MaxTileDistribution: map[int]int{32: 2, 2: 3, 16: 5}, RewardDistribution: map[int]int{6: 2, 2: 3, 5: 5},
		AverageScore: big.NewRat(12345, 100), MaxScore: 300, MaxRewardPlayers: 2,
		ActualMaxRewardRate: big.NewRat(1, 5), MaxRewardAllowedRate: big.NewRat(1, 5), Status: "OK",
	}
	var first, second bytes.Buffer
	if err := report.Write(&first, result); err != nil {
		t.Fatal(err)
	}
	if err := report.Write(&second, result); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatal("unstable output")
	}
	for _, text := range []string{"Игроков: 10", "Лимит ходов: 100", "Seed: 42", "Стратегия: random", "Порог максимальной награды: 32%", "| 2% | 3 |\n| 16% | 5 |\n| 32% | 2 |", "| 2 | 3 |\n| 5 | 5 |\n| 6 | 2 |", "Средний score: 123.45", "Максимальный score: 300", "Максимальную награду получили: 2 из 10", "Фактическая доля: 1/5 (20.00%)", "Допустимая доля: 1/5 (20.00%)", "Статус: OK"} {
		if !strings.Contains(first.String(), text) {
			t.Errorf("missing %q", text)
		}
	}
	result.Status = "FAILED"
	second.Reset()
	if err := report.Write(&second, result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(second.String(), "Статус: FAILED") {
		t.Fatal("missing failed status")
	}
	sentinel := errors.New("write failed")
	if err := report.Write(failingWriter{sentinel}, result); !errors.Is(err, sentinel) {
		t.Fatalf("error=%v", err)
	}
	if err := report.Write(shortWriter{}, result); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("error=%v", err)
	}
	if err := report.Write(io.Discard, simulation.Result{}); err == nil {
		t.Fatal("incomplete result accepted")
	}
}
