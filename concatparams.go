package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	newArgs := args[0]
	for _, str := range args[1:] {
		newArgs += "\n" + str
	}
	return newArgs
}
