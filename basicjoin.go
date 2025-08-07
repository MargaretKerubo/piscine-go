package piscine

func BasicJoin(elems []string) string {
	var newString string
	for _, word := range elems {
		newString += word
	}
	return newString
}
