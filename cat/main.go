package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printString(s string) {
	for _, ch := range s {
		z01.PrintRune(ch)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// Read from stdin and print to stdout
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			printString("ERROR: " + err.Error() + "\n")
			os.Exit(1)
		}
		return
	}

	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printString("ERROR: " + err.Error() + "\n")
			os.Exit(1)
		}
		io.Copy(os.Stdout, file)
		file.Close()
	}
}
