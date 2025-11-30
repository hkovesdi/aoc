package utils

import (
	"strconv"
	"strings"
)

type Coord struct {
	X int
	Y int
}

func (c Coord) Add(c2 Coord) Coord {
	return Coord{c.X + c2.X, c.Y + c2.Y}
}

func (c Coord) Sub(c2 Coord) Coord {
	return Coord{c.X - c2.X, c.Y - c2.Y}
}

func (c Coord) Equals(c2 Coord) bool {
	return c.X == c2.X && c.Y == c2.Y
}

func (c Coord) String() string {
	var res strings.Builder
	res.WriteString(strconv.Itoa(c.X))
	res.WriteString("|")
	res.WriteString(strconv.Itoa(c.Y))
	return res.String()
}

func GetDirs4() map[string]Coord {
	return map[string]Coord{
		"U": {X: 0, Y: -1}, // Up
		"R": {X: 1, Y: 0},  // Right
		"D": {X: 0, Y: 1},  // Down
		"L": {X: -1, Y: 0}, // Left
	}
}
