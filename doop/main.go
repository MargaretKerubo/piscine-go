package main

import "os"

func addValues(a, b int64) int64 {
	return a + b
}

func subtractValues(a, b int64) int64 {
	return a - b
}

func multiplyValues(a, b int64) int64 {
	return a * b
}

func divideValues(a, b int64) int64 {
	return a / b
}

func moduloValues(a, b int64) int64 {
	return a % b
}

func applyFunc(f func(int64, int64) int64, x, y int64) int64 {
	return f(x, y)
}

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
		result = applyFunc(addValues, a, c)

	case "-":
		result = applyFunc(subtractValues, a, c)

	case "*":
		result = applyFunc(multiplyValues, a, c)

	case "/":
		if c == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		result = applyFunc(divideValues, a, c)

	case "%":
		if c == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		result = applyFunc(moduloValues, a, c)

	default:
		return
	}

	os.Stdout.WriteString(intToString(result) + "\n")
}
