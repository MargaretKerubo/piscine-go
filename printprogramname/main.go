package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) > 0 {
		path := os.Args[0]
		nameStart := 0

		for i, ch := range path {
			if ch == '/' || ch == '\\' {
				nameStart = i + 1
			}
		}

		for _, ch := range path[nameStart:] {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}
