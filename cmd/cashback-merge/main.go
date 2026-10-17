// Package main запускает игру с консольного ввода-вывода.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
