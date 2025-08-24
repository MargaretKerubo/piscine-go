package main

import (
	"fmt"
	"os"
)

func stringToInt(s string) (int, bool) {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

func main() {
	args := os.Args[1:]

	if len(args) < 3 || args[0] != "-c" {
		fmt.Printf("Usage: go run . -c <number> <file1> [file2...]\n")
		os.Exit(1)
	}

	count, ok := stringToInt(args[1])
	if !ok {
		fmt.Printf("Invalid byte count: %s\n", args[1])
		os.Exit(1)
	}

	files := args[2:]
	exitCode := 0

	for i, filename := range files {
		data, err := os.ReadFile(filename)
		if err != nil {
			fmt.Printf("%s\n", err.Error())
			exitCode = 1
			continue
		}

		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", filename)
		}

		start := len(data) - count
		if start < 0 {
			start = 0
		}
		fmt.Print(string(data[start:]))
	}

	os.Exit(exitCode)
}
