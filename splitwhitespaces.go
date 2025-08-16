package piscine

func SplitWhiteSpaces(s string) []string {
	if s == "" {
		return nil
	}

	newS := []string{}
	inWord := true
	word := ""

	for _, r := range s {
		if r != '\n' && r != '\t' && r != ' ' {
			word += string(r)
		} else {
			inWord = false
			word = ""
		}
	}

	if !inWord {
		newS = append(newS, word)
	}
	return newS
}
