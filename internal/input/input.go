package input

import (
	"aoc/internal/utils"
	"os"
	"strings"
)

type Input struct {
	Raw string
}

func (i *Input) New(path string) Input {
	contents, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	i.Raw = string(contents)
	return *i
}

func (i Input) ToIntGrid() [][]int {
	input := i.ToStringArr()
	arr := make([][]int, len(input))

	for i, line := range input {
		nums := strings.Split(line, " ")
		arr[i] = make([]int, len(nums))
		for j := 0; j < len(nums); j++ {
			arr[i][j] = utils.ParseInt(nums[j])
		}
	}

	return arr
}

func (i Input) ToStringGrid() [][]string {
	arr := i.ToStringArr()
	res := make([][]string, len(arr))

	for i := 0; i < len(arr); i++ {
		res[i] = strings.Split(arr[i], "")
	}

	return res
}

func (i Input) ToStringArr() []string {
	return strings.Split(strings.ReplaceAll(i.Raw, "\r\n", "\n"), "\n")
}
