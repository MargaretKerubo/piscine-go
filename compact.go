package piscine

func Compact(ptr *[]string) int {
	newSlice := []string{}
	zeroElem := ""
	count := 0

	for _, elem := range *ptr {
		if elem != zeroElem {
			newSlice = append(newSlice, elem)
			count++
		}
	}

	*ptr = newSlice
	return count
}
