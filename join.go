package piscine

func Join(strs []string, sep string) string {
	newStr := strs[0]

	for _, word := range strs[1:] {
		newStr += sep + word
	}
	return newStr
}
