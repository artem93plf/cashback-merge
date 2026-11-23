package main

import (
	"cashbackmerge/config"
	"cashbackmerge/report"
	"cashbackmerge/simulation"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "usage: cashback-merge simulate --config FILE --players N --strategy random --seed 42 --output FILE")
		return 2
	}
	if args[0] == "--help" || args[0] == "-h" {
		if _, err := fmt.Fprintln(stdout, "usage: cashback-merge simulate --config FILE --players N --strategy random --seed 42 --output FILE"); err != nil {
			return 1
		}
		return 0
	}
	if args[0] != "simulate" {
		_, _ = fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		return 2
	}
	flags := flag.NewFlagSet("simulate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "campaign JSON file (required)")
	players := flags.Int("players", 0, "number of players, greater than zero (required)")
	strategy := flags.String("strategy", "random", "player strategy: random")
	seed := flags.Int64("seed", 42, "simulation seed")
	output := flags.String("output", "", "Markdown report file (required)")
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *configPath == "" || *output == "" || *players <= 0 || *strategy != "random" {
		_, _ = fmt.Fprintln(stderr, "provide --config, --output, --players > 0 and --strategy random; positional arguments are not supported")
		return 2
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "load config: %v\n", err)
		return 1
	}
	if err = checkReportPath(*configPath, *output); err != nil {
		_, _ = fmt.Fprintf(stderr, "output path: %v\n", err)
		return 1
	}
	result, err := simulation.Run(cfg, simulation.Options{Players: *players, Seed: *seed, Strategy: *strategy})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "simulate: %v\n", err)
		return 1
	}
	if err := saveReport(*output, result); err != nil {
		_, _ = fmt.Fprintf(stderr, "save report: %v\n", err)
		return 1
	}
	if _, err := fmt.Fprintf(stdout, "Report saved to %s. Status: %s\n", *output, result.Status); err != nil {
		return 1
	}
	return 0
}

func checkReportPath(configPath, outputPath string) error {
	input, err := os.Stat(configPath)
	if err != nil {
		return err
	}
	output, err := os.Stat(outputPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if os.SameFile(input, output) {
		return fmt.Errorf("config and output must refer to different files")
	}
	return nil
}

func saveReport(path string, result simulation.Result) error {
	// #nosec G304 -- пользователь явно задает путь итогового отчета.
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	writeErr := report.Write(file, result)
	closeErr := file.Close()
	return errors.Join(writeErr, closeErr)
}
