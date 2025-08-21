package piscine

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}

	swapped := true
	for swapped {
		swapped = false
		curr := l
		for curr != nil && curr.Next != nil {
			if curr.Data > curr.Next.Data {
				// swap the payloads (Data fields)
				curr.Data, curr.Next.Data = curr.Next.Data, curr.Data
				swapped = true
			}
			curr = curr.Next
		}
	}
	return l
}
