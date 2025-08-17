package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func printNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		if n == -9223372036854775808 { // min int case
			printNbr(922337203685477580)
			z01.PrintRune('8')
			return
		}
		n = -n
	}

	if n >= 10 {
		printNbr(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)

	printStr("x = ")
	printNbr(points.x)
	printStr(", y = ")
	printNbr(points.y)
	z01.PrintRune('\n')
}
