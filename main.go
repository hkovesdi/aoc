package main

import (
	_ "aoc/internal/autoload"
	"aoc/internal/runner"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run . <year> <day>")
		return
	}

	year, _ := strconv.Atoi(os.Args[1])
	day, _ := strconv.Atoi(os.Args[2])

	if err := runner.Run(year, day); err != nil {
		fmt.Println("Error:", err)
	}
}
