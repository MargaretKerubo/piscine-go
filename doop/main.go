package main

import "os"

// func addValues(a, b int64) int64 {
// 	return a + b
// }

// func subtractValues(a, b int64) int64 {
// 	return a - b
// }

// func multiplyValues(a, b int64) int64 {
// 	return a * b
// }

// func divideValues(a, b int64) int64 {
// 	return a / b
// }

// func moduloValues(a, b int64) int64 {
// 	return a % b
// }

// func applyFunc(f func(int64, int64) int64, x, y int64) int64 {
// 	return f(x, y)
// }

func intToString(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte(n%10) + '0'}, digits...)
		n /= 10
	}
	if neg {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}

func atoi(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	if s == "" {
		return 0, false
	}

	var num int64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		d := int64(ch - '0')
		if num > (9223372036854775807-d)/10 {
			return 0, false // overflow
		}
		num = num*10 + d
	}
	if neg {
		num = -num
	}
	return num, true
}

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	b := args[1]
	a, ok1 := atoi(args[0])
	c, ok2 := atoi(args[2])
	if !ok1 || !ok2 {
		return
	}

	var result int64
	switch b {
	case "+":
		if (a > 0 && c > 9223372036854775807-a) || (c > 0 && a > 9223372036854775807-c) ||
			(a < 0 && c < -9223372036854775808-a) || (c < 0 && a < -9223372036854775808-c) {
			return
		}
		result = a + c

	case "-":
		if (a < 0 && c > 0 && a < -9223372036854775808+c) ||
			(a > 0 && c < 0 && a > 9223372036854775807+c) {
			return
		}
		result = a - c

	case "*":
		if a != 0 && c != 0 {
			absNum1 := a
			if a < 0 {
				absNum1 = -a
			}
			absNum2 := c
			if c < 0 {
				absNum2 = -c
			}
			if absNum1 > 9223372036854775807/absNum2 {
				return
			}
			if (a == -9223372036854775808 && c == -1) || (c == -9223372036854775808 && a == -1) {
				return
			}
		}
		result = a * c

	case "/":
		if c == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		if a == -9223372036854775808 && c == -1 {
			return
		}
		result = a / c

	case "%":
		if c == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		result = a % c

	default:
		return
	}

	os.Stdout.WriteString(intToString(result) + "\n")
}
