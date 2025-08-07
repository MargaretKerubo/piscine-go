package piscine

func IsPrintable(s string) bool {
	if len(s) == 0 {
		return false
	}

	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}
