package utils

import "strconv"

func ParseInt(str string) int {
	intval, err := strconv.Atoi(str)

	if err != nil {
		panic(err)
	}

	return intval
}

func ParseInt64(str string) int64 {
	intval, err := strconv.ParseInt(str, 10, 64)

	if err != nil {
		panic(err)
	}

	return intval
}
