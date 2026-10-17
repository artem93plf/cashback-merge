package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLI(t *testing.T) {
	output := filepath.Join(t.TempDir(), "report.md")
	args := []string{"simulate", "--config", "../../testdata/config.json", "--players", "20", "--seed", "42", "--output", output}
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, &stderr)
	}
	// #nosec G304 -- читаем отчет из временного каталога этого теста.
	first, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(first), "Статус: FAILED") {
		t.Fatal("expected saved FAILED report")
	}
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, &stderr)
	}
	// #nosec G304 -- читаем отчет из временного каталога этого теста.
	second, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("CLI report is not reproducible")
	}
}

func TestCLIArguments(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		code int
	}{
		{"missing command", nil, 2},
		{"unknown command", []string{"play"}, 2},
		{"help", []string{"--help"}, 0},
		{"simulate help", []string{"simulate", "--help"}, 0},
		{"missing flags", []string{"simulate"}, 2},
		{"unknown flag", []string{"simulate", "--bad"}, 2},
		{"bad seed", []string{"simulate", "--seed", "oops"}, 2},
		{"zero players", []string{"simulate", "--config", "../../testdata/config.json", "--players", "0", "--output", "ignored"}, 2},
		{"unknown strategy", []string{"simulate", "--config", "../../testdata/config.json", "--players", "1", "--output", "ignored", "--strategy", "bad"}, 2},
		{"extra argument", []string{"simulate", "--config", "../../testdata/config.json", "--players", "1", "--output", "ignored", "extra"}, 2},
		{"missing config file", []string{"simulate", "--config", "missing.json", "--players", "1", "--output", "ignored"}, 1},
		{"invalid config", []string{"simulate", "--config", "../../testdata/config-invalid.json", "--players", "1", "--output", "ignored"}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.code {
				t.Fatalf("code=%d want=%d stderr=%s", code, tt.code, &stderr)
			}
		})
	}
}

func TestOutputError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	args := []string{"simulate", "--config", "../../testdata/config.json", "--players", "1", "--output", t.TempDir()}
	if code := run(args, &stdout, &stderr); code != 1 {
		t.Fatalf("code=%d stderr=%s", code, &stderr)
	}
}
