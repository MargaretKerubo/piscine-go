package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	signFound := false
	digitStarted := false

	for _, ch := range s {
		if !digitStarted {
			if ch == '-' && !signFound {
				sign = -1
				signFound = true
				continue
			} else if ch == '+' && !signFound {
				signFound = true
				continue
			}
		}

		if ch >= '0' && ch <= '9' {
			result = result*10 + int(ch-'0')
			digitStarted = true
		}
	}
	return result * sign
}
