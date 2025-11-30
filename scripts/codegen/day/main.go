package main

import (
	"aoc/internal/autoload"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const template = `package day${DAY}

import (
	"aoc/internal/input"
	"aoc/internal/runner"
)

type Day${DAY} struct {
	input input.Input
}

func init() {
	runner.Register("aoc/years/${YEAR}/day${DAY}", NewSolution)
}

func NewSolution(input input.Input) runner.Solution {
	return &Day${DAY}{input}
}

func (d *Day${DAY}) Solve() (any, any) {
	return "NOTIMPL", "NOTIMPL"
}
`

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run cmd/gen_day.go <year> <day>")
		os.Exit(1)
	}

	year := os.Args[1]
	dayInt, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}

	day := fmt.Sprintf("%02d", dayInt) // pad day to 2 digits

	// Build paths
	dir := filepath.Join("years", year, "day"+day)
	file := filepath.Join(dir, "day"+day+".go")

	// Make directory
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}

	// Replace placeholders in template
	content := template
	content = strings.ReplaceAll(content, "${YEAR}", year)
	content = strings.ReplaceAll(content, "${DAY}", day)

	// Write file
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		panic(err)
	}

	// Create empty input.txt
	fileInput := filepath.Join(dir, "input.txt")
	if _, err := os.Stat(fileInput); os.IsNotExist(err) {
		if err := os.WriteFile(fileInput, []byte(""), 0644); err != nil {
			panic(err)
		}
	}

	fmt.Println("Created:", file, "and", fileInput)

	autoload.GenAutoload()
}

func replace(s, old, new string) string {
	return string([]byte(os.Expand(s, func(key string) string {
		if key == old {
			return new
		}
		return old
	})))
}
