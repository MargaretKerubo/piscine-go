package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	i := 0

	if len(s) > 0 {
		switch s[0] {
		case '-':
			sign = -1
			i++
		case '+':
			i++
		}
	}

	for ; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0
		}

		result += result*0 + int(ch-'0')
	}
	return result * sign
}
