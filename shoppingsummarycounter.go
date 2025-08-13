package piscine

// import "strings"
func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	item := ""

	if str == "" {
		return result
	}

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			item += string(str[i])
		} else {
			result[item]++
			item = ""
		}
	}

	result[item]++
	return result
}
