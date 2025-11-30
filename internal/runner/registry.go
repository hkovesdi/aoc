package runner

import (
	"aoc/internal/input"
	"fmt"
)

var registry = map[string]func(input.Input) Solution{}

func Register(path string, constructor func(input.Input) Solution) {
	registry[path] = constructor
}

func LoadSolution(path string) (func(input.Input) Solution, error) {
	if c, ok := registry[path]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("no solution found for %s %v", path, registry)
}
