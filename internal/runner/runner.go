package runner

import (
	"fmt"
	"path/filepath"
	"time"

	"aoc/internal/input"
)

type Solution interface {
	Solve() (any, any)
}

func Run(year, day int) error {
	pkgPath := fmt.Sprintf("aoc/years/%d/day%02d", year, day)
	constructor, err := LoadSolution(pkgPath)
	if err != nil {
		return err
	}

	inputPath := filepath.Join("years", fmt.Sprintf("%d", year), fmt.Sprintf("day%02d", day), "input.txt")

	input := input.Input{}

	sol := constructor(input.New(inputPath))

	now := time.Now()
	p1, p2 := sol.Solve()

	fmt.Printf("Year %d Day %d\n", year, day)
	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
	since := time.Since(now)
	println(fmt.Sprintf("Took: %s", since))
	return nil
}
