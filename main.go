package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <file.txt>")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// 1. Read and validate the file, build the colony.
	colony, err := ParseColony(string(data))
	if err != nil {
		fmt.Println(err)
		return
	}

	// 2. Find the best set of paths.
	paths := FindBestPaths(colony)
	if len(paths) == 0 {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// 3. Print the file, a blank line, then every turn.
	fmt.Println(colony.Raw)
	fmt.Println()
	for _, line := range Simulate(colony.Ants, paths) {
		fmt.Println(line)
	}
}
