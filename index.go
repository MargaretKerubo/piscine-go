package piscine

func Index(s string, toFind string) int {
	sLen := len(s)
	subLen := len(toFind)

	if subLen == 0 {
		return 0
	}

	for i := 0; i <= sLen-subLen; i++ {
		match := true
		for j := 0; j < subLen; j++ {
			if s[i+j] != toFind[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}

	return -1
}
