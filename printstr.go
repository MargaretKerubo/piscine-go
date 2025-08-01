package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	x := len(s)
	for i := 0; i < x; i++ {
		z01.PrintRune(rune(s[i]))
	}
}
