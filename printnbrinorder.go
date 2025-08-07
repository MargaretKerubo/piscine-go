package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}

	var digits []int
	if n == 0 {
		digits = append(digits, 0)
	} else {
		for n > 0 {
			digits = append(digits, n%10)
			n = n / 10
		}
	}

	for i := 0; i < len(digits); i++ {
		for j := i + 1; j < len(digits); j++ {
			if digits[j] < digits[i] {
				digits[i], digits[j] = digits[j], digits[i]
			}
		}
	}

	for _, d := range digits {
		z01.PrintRune(rune(d + '0'))
	}
	z01.PrintRune('\n')
}
