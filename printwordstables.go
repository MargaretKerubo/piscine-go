package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	if len(a) == 0 {
		return
	}

	for i := 0; i < len(a); i++ {
		word := a[i]
		for _, r := range word {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
