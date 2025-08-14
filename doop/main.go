package main

import (
	"os"

	"github.com/01-edu/z01"
)

func addValues(a, b int) int {
	return a + b
}

func subtractValues(a, b int) int {
	return a - b
}

func multiplyValues(a, b int) int {
	return a * b
}

func divideValues(a, b int) int {
	return a / b
}

func moduloValues(a, b int) int {
	return a % b
}

func applyFunc(f func(int, int) int, x, y int) int {
	answer := f(x, y)
	return answer
}

func main() {
	args := os.Args[1:]
	a := args[0]
	b := args[1]
	c := args[2]

	if len(args) > 3 || len(args) < 3 {
		return
	}

	neg := false
	start := 0
	if a[0] == '-' || c[0] == '-' {
		neg = true
		start = 1
	} else if a[0] == '+' || c[0] == '+' {
		start = 1
	}

	numA := 0
	for i := start; i < len(a); i++ {
		ch := a[i]
		if ch < '0' || ch > '9' {
			return
		}
		numA = numA*10 + int(ch-'0')
	}

	numB := 0
	for i := start; i < len(c); i++ {
		ch := c[i]
		if ch < '0' || ch > '9' {
			return
		}
		numB = numB*10 + int(ch-'0')
	}

	if neg {
		numA, numB = -numA, -numB
	}

	result := 0
	switch b {
	case "+":
		result = applyFunc(addValues, numA, numB)

	case "-":
		result = applyFunc(subtractValues, numA, numB)

	case "*":
		result = applyFunc(multiplyValues, numA, numB)

	case "/":
		if numB == 0 {
			mess1 := "No division by 0"
			for _, r := range mess1 {
				z01.PrintRune(r)
			}
		}
		result = applyFunc(divideValues, numA, numB)

	case "%":
		if numB == 0 {
			mess2 := "No division by 0"
			for _, r := range mess2 {
				z01.PrintRune(r)
			}
		}
		result = applyFunc(moduloValues, numA, numB)

	default:
		return
	}

	z01.PrintRune(rune(result))
}
