package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	newArgs := ""
	for _, str := range args {
		newArgs = str + "\n"
	}
	return newArgs
}
