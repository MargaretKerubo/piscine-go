package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	// Initialize result map
	result := make(map[string]int)

	// Handle empty string case
	if str == "" {
		return result
	}

	// Split the string into individual items
	items := strings.Split(str, " ")

	// Count occurrences of each item
	for _, item := range items {
		// Trim any whitespace and skip empty strings
		item = strings.TrimSpace(item)
		if item != "" {
			result[item]++
		}
	}

	return result
}
