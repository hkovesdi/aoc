package autoload

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func GenAutoload() {
	base := "years"

	var imports []string

	filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		// fmt.Println(path)
		if err != nil {
			return err
		}

		if !d.IsDir() {
			return nil
		}

		if strings.Count(path, string(os.PathSeparator)) == 2 && strings.Contains(path, "day") {
			imports = append(imports, fmt.Sprintf("_ %q", "aoc/"+filepath.ToSlash(path)))
		}
		return nil
	})

	out := `// Code generated — DO NOT EDIT.
package autoload

import (
` + strings.Join(imports, "\n") + `
)
`

	err := os.WriteFile("internal/autoload/main.go", []byte(out), 0644)
	if err != nil {
		panic(err)
	}

	fmt.Println("autoload.go")
}
